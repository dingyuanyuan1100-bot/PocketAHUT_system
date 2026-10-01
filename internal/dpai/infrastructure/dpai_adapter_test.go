package infrastructure

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// dpaiSignedToken 构造上游风格的签名 token（base64payload:timestamp:signature）。
func dpaiSignedToken(t *testing.T, applicationID string) string {
	t.Helper()
	payload, err := json.Marshal(map[string]string{"application_id": applicationID})
	require.NoError(t, err)
	return base64.RawURLEncoding.EncodeToString(payload) + ":1x2y:signature"
}

// newAdapter 构造显式配置了 access_token / app_id 的适配器。
func newAdapter(srv *httptest.Server) *Adapter {
	return NewAdapter(&http.Transport{}, nil, "", srv.URL, "acc-1", "app-1")
}

// newAutoAdapter 构造两者都留空的适配器（走自动发现）。
func newAutoAdapter(srv *httptest.Server) *Adapter {
	return NewAdapter(&http.Transport{}, nil, "", srv.URL, "", "")
}

// TestDpaiUpstreamFailureIsNotReportedAsEmptySuccess 上游非 200 必须上抛错误，不得当成空成功。
// 回归：doEnvelope 对非 200 直接 return resp, nil，调用方只特判 401，
// 于是上游 500/502/门户错误页被当成「无聊天记录」成功返回，前端静默显示空。
func TestDpaiUpstreamFailureIsNotReportedAsEmptySuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte("<html>bad gateway</html>"))
	}))
	t.Cleanup(srv.Close)

	records, err := newAdapter(srv).ChatRecords(context.Background(), dpaiSignedToken(t, "app-1"), "conv-1", 1, 20)

	require.Error(t, err, "上游故障不得被当作空列表成功返回")
	require.Nil(t, records)
}

// TestDpaiSessionExpiredStillSignalsUnauthorized 401 仍必须保留为会话过期信号（自动刷新依赖它）。
func TestDpaiSessionExpiredStillSignalsUnauthorized(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)

	_, err := newAdapter(srv).ChatRecords(context.Background(), dpaiSignedToken(t, "app-1"), "conv-1", 1, 20)

	require.ErrorIs(t, err, dpaiDomain.ErrUnauthorized)
}

// ---------- 认证 ----------

func TestDpaiAuthenticateUsesConfiguredAccessToken(t *testing.T) {
	var discoveryHits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			discoveryHits.Add(1)
			http.Redirect(w, r, "/ui/chat/acc-other", http.StatusFound)
			return
		}
		require.Equal(t, dpaiAuthPath, r.URL.Path)
		var body struct {
			AccessToken string `json:"access_token"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		require.Equal(t, "acc-1", body.AccessToken, "显式配置应优先于自动发现")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":200,"message":"成功","data":"` + dpaiSignedToken(t, "app-1") + `"}`))
	}))
	t.Cleanup(srv.Close)

	token, err := newAdapter(srv).Authenticate(context.Background())

	require.NoError(t, err)
	assert.NotEmpty(t, token)
	assert.Zero(t, discoveryHits.Load(), "已配置 access_token 时不应探测站点首页")
}

func TestDpaiAuthenticateAutoDiscoversAccessTokenAndAppID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			http.Redirect(w, r, "/ui/chat/acc-auto", http.StatusFound)
		case dpaiAuthPath:
			var body struct {
				AccessToken string `json:"access_token"`
			}
			require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			require.Equal(t, "acc-auto", body.AccessToken, "应使用自动发现的 access_token")
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"code":200,"message":"成功","data":"` + dpaiSignedToken(t, "app-auto") + `"}`))
		case "/api/application/app-auto/chat/open":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"code":200,"message":"成功","data":"conv-1"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	c := newAutoAdapter(srv)
	token, err := c.Authenticate(context.Background())
	require.NoError(t, err)

	conversationID, err := c.OpenConversation(context.Background(), token)

	require.NoError(t, err)
	assert.Equal(t, "conv-1", conversationID, "app_id 应从 token 载荷解析并用于建会话")
}

func TestDpaiAutoDiscoveryCachesResults(t *testing.T) {
	var authHits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			authHits.Add(1)
			http.Redirect(w, r, "/ui/chat/acc-auto", http.StatusFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":200,"message":"成功","data":"` + dpaiSignedToken(t, "app-auto") + `"}`))
	}))
	t.Cleanup(srv.Close)

	c := newAutoAdapter(srv)
	_, err := c.Authenticate(context.Background())
	require.NoError(t, err)
	_, err = c.Authenticate(context.Background())
	require.NoError(t, err)

	assert.Equal(t, int64(1), authHits.Load(), "站点探测结果应被缓存")
}

func TestDpaiAutoDiscoveryFailureIsRetried(t *testing.T) {
	var hits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			if hits.Add(1) == 1 {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("<html></html>"))
				return
			}
			http.Redirect(w, r, "/ui/chat/acc-auto", http.StatusFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":200,"message":"成功","data":"` + dpaiSignedToken(t, "app-auto") + `"}`))
	}))
	t.Cleanup(srv.Close)

	c := newAutoAdapter(srv)
	_, err := c.Authenticate(context.Background())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "未能从站点跳转解析 access_token")

	_, err = c.Authenticate(context.Background())

	require.NoError(t, err, "失败不应被缓存，下次调用应重试")
	assert.Equal(t, int64(2), hits.Load())
}

func TestDpaiAuthenticateEmptyTokenIsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":200,"message":"成功","data":""}`))
	}))
	t.Cleanup(srv.Close)

	_, err := newAdapter(srv).Authenticate(context.Background())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "响应为空")
}

func TestDpaiAuthenticateRejectsTokenWithoutApplicationID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/ui/chat/acc-auto", http.StatusFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":200,"message":"成功","data":"` + base64.RawURLEncoding.EncodeToString([]byte(`{"user_id":"u"}`)) + `:1x:y"}`))
	}))
	t.Cleanup(srv.Close)

	_, err := newAutoAdapter(srv).Authenticate(context.Background())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "缺少 application_id")
}

// ---------- 会话 ----------

func TestDpaiOpenConversationUsesBareAuthorizationHeader(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/api/application/app-1/chat/open", r.URL.Path)
		require.Equal(t, "tok-1", r.Header.Get("AUTHORIZATION"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":200,"message":"成功","data":"conv-1"}`))
	}))
	t.Cleanup(srv.Close)

	conversationID, err := newAdapter(srv).OpenConversation(context.Background(), "tok-1")

	require.NoError(t, err)
	assert.Equal(t, "conv-1", conversationID)
}

func TestDpaiOpenConversationUnauthorized(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)

	_, err := newAdapter(srv).OpenConversation(context.Background(), "tok-1")

	require.ErrorIs(t, err, dpaiDomain.ErrUnauthorized)
}

// ---------- 对话 ----------

func TestDpaiChatMessageStreamsSSE(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/api/application/chat_message/conv-1", r.URL.Path)
		require.Equal(t, "tok-1", r.Header.Get("AUTHORIZATION"))
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"content\":\"你好\",\"is_end\":false}\n\n"))
		_, _ = w.Write([]byte("data: {\"content\":\"\",\"is_end\":true}\n\n"))
	}))
	t.Cleanup(srv.Close)

	stream, err := newAdapter(srv).chatMessage(context.Background(), "tok-1", "conv-1", "hi")

	require.NoError(t, err)
	defer stream.Close()
	raw, err := io.ReadAll(stream)
	require.NoError(t, err)
	assert.Contains(t, string(raw), `"is_end":true`)
}

func TestDpaiChatMessageUnauthorized(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)

	_, err := newAdapter(srv).chatMessage(context.Background(), "tok-1", "conv-1", "hi")

	require.ErrorIs(t, err, dpaiDomain.ErrUnauthorized)
}

func TestDpaiChatMessageRateLimited(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(461)
	}))
	t.Cleanup(srv.Close)

	_, err := newAdapter(srv).chatMessage(context.Background(), "tok-1", "conv-1", "hi")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "过于频繁")
}

// ---------- 历史 ----------

func TestDpaiChatRecordsRequiresOrderAscParam(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/api/application/app-1/chat/conv-1/chat_record/2/10", r.URL.Path)
		require.Equal(t, "true", r.URL.Query().Get("order_asc"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":200,"message":"成功","data":{"total":1,"records":[{"id":"r1","chat_id":"conv-1","problem_text":"hi","answer_text":"yo","vote_status":"-1"}]}}`))
	}))
	t.Cleanup(srv.Close)

	records, err := newAdapter(srv).ChatRecords(context.Background(), "tok-1", "conv-1", 2, 10)

	require.NoError(t, err)
	require.Len(t, records, 1)
	assert.Equal(t, "hi", records[0].Question)
	assert.Equal(t, "yo", records[0].Answer)
	assert.Equal(t, "conv-1", records[0].ConversationID)
}

func TestDpaiChatRecordsUpstreamErrorSurfacesMessage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":500,"message":"该字段不能为 null","data":null}`))
	}))
	t.Cleanup(srv.Close)

	_, err := newAdapter(srv).ChatRecords(context.Background(), "tok-1", "conv-1", 1, 20)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "该字段不能为 null")
}

// ---------- 纯函数 ----------

func TestParseAccessTokenFromLocation(t *testing.T) {
	cases := map[string]string{
		"/ui/chat/b9ca295284eeb919":               "b9ca295284eeb919",
		"https://dpai.ahut.edu.cn/ui/chat/abc123": "abc123",
		"/ui/chat/abc123?from=root":               "abc123",
		"/ui/chat/abc123/":                        "abc123",
		"/ui/":                                    "",
		"https://dpai.ahut.edu.cn/other/chat/abc": "",
		"": "",
	}
	for location, want := range cases {
		assert.Equal(t, want, parseAccessTokenFromLocation(location), "location=%s", location)
	}
}

func TestParseApplicationID(t *testing.T) {
	valid := base64.RawURLEncoding.EncodeToString([]byte(`{"application_id":"app-9"}`))

	got, err := parseApplicationID(valid + ":1x2y:sig")
	require.NoError(t, err)
	assert.Equal(t, "app-9", got)

	padded := base64.URLEncoding.EncodeToString([]byte(`{"application_id":"app-pad"}`))
	got, err = parseApplicationID(padded + ":1x2y:sig")
	require.NoError(t, err)
	assert.Equal(t, "app-pad", got)

	_, err = parseApplicationID(base64.RawURLEncoding.EncodeToString([]byte(`{"user_id":"u"}`)) + ":1x:y")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "缺少 application_id")
}

func TestToChatRecordsMapsUpstreamFields(t *testing.T) {
	records := toChatRecords([]dpaiChatRecordPayload{{
		ID:          "r1",
		ChatID:      "c1",
		ProblemText: "问题",
		AnswerText:  "回答",
		CreatedAt:   "2026-09-17T10:00:00",
	}})

	require.Len(t, records, 1)
	assert.Equal(t, "r1", records[0].ID)
	assert.Equal(t, "c1", records[0].ConversationID)
	assert.Equal(t, "问题", records[0].Question)
	assert.Equal(t, "回答", records[0].Answer)
	assert.Equal(t, "2026-09-17T10:00:00", records[0].CreatedAt)
}

func TestToChatRecordsEmptyStaysEmpty(t *testing.T) {
	records := toChatRecords(nil)

	require.NotNil(t, records)
	assert.Empty(t, records)
}

func TestDpaiSessionExpiredContract(t *testing.T) {
	cases := []struct {
		name string
		call func(c *Adapter) error
	}{
		{"OpenConversation", func(c *Adapter) error {
			_, err := c.OpenConversation(context.Background(), "tok")
			return err
		}},
		{"ChatMessage", func(c *Adapter) error {
			_, err := c.chatMessage(context.Background(), "tok", "conv", "hi")
			return err
		}},
		{"ChatMessageStream", func(c *Adapter) error {
			return c.ChatMessageStream(context.Background(), "tok", "conv", "hi", func(dpaiDomain.Chunk) bool { return true })
		}},
		{"ChatRecords", func(c *Adapter) error {
			_, err := c.ChatRecords(context.Background(), "tok", "conv", 1, 20)
			return err
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusUnauthorized)
			}))
			t.Cleanup(srv.Close)

			require.ErrorIs(t, tc.call(newAdapter(srv)), dpaiDomain.ErrUnauthorized)
		})
	}
}

func TestDpaiAuthenticateIsNotSessionExpired(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)

	_, err := newAdapter(srv).Authenticate(context.Background())

	require.Error(t, err)
	assert.NotErrorIs(t, err, dpaiDomain.ErrUnauthorized)
}

const upstreamSSE = "data: {\"chat_id\":\"c1\",\"content\":\"你\",\"is_end\":false,\"node_id\":\"n1\",\"usage\":{\"prompt_tokens\":0,\"completion_tokens\":0,\"total_tokens\":0}}\n\n" +
	"data: {\"content\":\"好\",\"reasoning_content\":\"想一想\",\"is_end\":false}\n\n" +
	"data: {\"content\":\"\",\"is_end\":true,\"usage\":{\"prompt_tokens\":3,\"completion_tokens\":2,\"total_tokens\":5}}\n\n"

func TestScanDpaiChatStreamParsesChunks(t *testing.T) {
	var chunks []dpaiDomain.Chunk

	err := scanDpaiChatStream(strings.NewReader(upstreamSSE), func(chunk dpaiDomain.Chunk) bool {
		chunks = append(chunks, chunk)
		return true
	})

	require.NoError(t, err)
	require.Len(t, chunks, 3)
	assert.Equal(t, "你", chunks[0].Content)
	assert.False(t, chunks[0].IsEnd)
	assert.Equal(t, "好", chunks[1].Content)
	assert.Equal(t, "想一想", chunks[1].ReasoningContent)
	assert.True(t, chunks[2].IsEnd)
	assert.Equal(t, dpaiDomain.Usage{PromptTokens: 3, CompletionTokens: 2, TotalTokens: 5}, chunks[2].Usage)
}

func TestScanDpaiChatStreamStopsOnFalse(t *testing.T) {
	var count int

	err := scanDpaiChatStream(strings.NewReader(upstreamSSE), func(dpaiDomain.Chunk) bool {
		count++
		return false
	})

	require.NoError(t, err, "提前停止不是错误")
	assert.Equal(t, 1, count)
}

func TestScanDpaiChatStreamRejectsMalformedChunk(t *testing.T) {
	err := scanDpaiChatStream(strings.NewReader("data: {not json}\n\n"), func(dpaiDomain.Chunk) bool { return true })

	require.Error(t, err)
	assert.Contains(t, err.Error(), "解析上游流分块失败")
}

func TestScanDpaiChatStreamIgnoresNonDataLines(t *testing.T) {
	var count int

	err := scanDpaiChatStream(strings.NewReader(": keep-alive\n\nevent: ping\n\ndata: {\"content\":\"a\",\"is_end\":true}\n\n"), func(dpaiDomain.Chunk) bool {
		count++
		return true
	})

	require.NoError(t, err)
	assert.Equal(t, 1, count)
}

func TestDpaiChatMessageStreamCallback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/api/application/chat_message/conv-1", r.URL.Path)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte(upstreamSSE))
	}))
	t.Cleanup(srv.Close)

	var content strings.Builder
	err := newAdapter(srv).ChatMessageStream(context.Background(), "tok-1", "conv-1", "hi", func(chunk dpaiDomain.Chunk) bool {
		content.WriteString(chunk.Content)
		return true
	})

	require.NoError(t, err)
	assert.Equal(t, "你好", content.String())
}

func TestDpaiChatMessageStreamPropagatesUnauthorized(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)

	err := newAdapter(srv).ChatMessageStream(context.Background(), "tok-1", "conv-1", "hi", func(dpaiDomain.Chunk) bool { return true })

	require.ErrorIs(t, err, dpaiDomain.ErrUnauthorized)
}

func TestScanDpaiChatStreamRejectsStreamWithoutEndMarker(t *testing.T) {
	err := scanDpaiChatStream(strings.NewReader("data: {\"content\":\"半\"}\n\n"), func(dpaiDomain.Chunk) bool { return true })

	require.ErrorIs(t, err, dpaiDomain.ErrStreamIncomplete)
}

func TestScanDpaiChatStreamAllowsEarlyStopWithoutEndMarker(t *testing.T) {
	err := scanDpaiChatStream(strings.NewReader("data: {\"content\":\"a\"}\n\n"), func(dpaiDomain.Chunk) bool { return false })

	require.NoError(t, err)
}
