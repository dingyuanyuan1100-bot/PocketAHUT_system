package client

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
	"github.com/go-resty/resty/v2"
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

// newTestClient 构造显式配置了 access_token / app_id 的客户端。
func newDpaiClient(srv *httptest.Server) *DpaiClient {
	return NewDpaiClient(&http.Transport{}, "", srv.URL, "acc-1", "app-1")
}

// newAutoTestClient 构造两者都留空的客户端（走自动发现）。
func newAutoDpaiClient(srv *httptest.Server) *DpaiClient {
	return NewDpaiClient(&http.Transport{}, "", srv.URL, "", "")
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

	token, err := newDpaiClient(srv).Authenticate(context.Background())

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

	c := newAutoDpaiClient(srv)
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

	c := newAutoDpaiClient(srv)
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
				// 首次模拟站点未按预期跳转。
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

	c := newAutoDpaiClient(srv)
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

	_, err := newDpaiClient(srv).Authenticate(context.Background())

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

	_, err := newAutoDpaiClient(srv).Authenticate(context.Background())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "缺少 application_id")
}

// ---------- 会话 ----------

func TestDpaiOpenConversationUsesBareAuthorizationHeader(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/api/application/app-1/chat/open", r.URL.Path)
		// 上游要求裸 token，无 Bearer 前缀。
		require.Equal(t, "tok-1", r.Header.Get("AUTHORIZATION"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":200,"message":"成功","data":"conv-1"}`))
	}))
	t.Cleanup(srv.Close)

	conversationID, err := newDpaiClient(srv).OpenConversation(context.Background(), "tok-1")

	require.NoError(t, err)
	assert.Equal(t, "conv-1", conversationID)
}

func TestDpaiOpenConversationUnauthorized(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)

	_, err := newDpaiClient(srv).OpenConversation(context.Background(), "tok-1")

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

	stream, err := newDpaiClient(srv).ChatMessage(context.Background(), "tok-1", "conv-1", "hi")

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

	_, err := newDpaiClient(srv).ChatMessage(context.Background(), "tok-1", "conv-1", "hi")

	require.ErrorIs(t, err, dpaiDomain.ErrUnauthorized)
}

func TestDpaiChatMessageRateLimited(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(461)
	}))
	t.Cleanup(srv.Close)

	_, err := newDpaiClient(srv).ChatMessage(context.Background(), "tok-1", "conv-1", "hi")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "过于频繁")
}

// ---------- 历史 ----------

func TestDpaiChatRecordsRequiresOrderAscParam(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/api/application/app-1/chat/conv-1/chat_record/2/10", r.URL.Path)
		// 上游缺失 order_asc 时返回 500，必须带上。
		require.Equal(t, "true", r.URL.Query().Get("order_asc"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":200,"message":"成功","data":{"total":1,"records":[{"id":"r1","chat_id":"conv-1","problem_text":"hi","answer_text":"yo","vote_status":"-1"}]}}`))
	}))
	t.Cleanup(srv.Close)

	records, err := newDpaiClient(srv).ChatRecords(context.Background(), "tok-1", "conv-1", 2, 10)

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

	_, err := newDpaiClient(srv).ChatRecords(context.Background(), "tok-1", "conv-1", 1, 20)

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

	// 带 padding 的标准 base64 也应接受。
	padded := base64.URLEncoding.EncodeToString([]byte(`{"application_id":"app-pad"}`))
	got, err = parseApplicationID(padded + ":1x2y:sig")
	require.NoError(t, err)
	assert.Equal(t, "app-pad", got)

	_, err = parseApplicationID(base64.RawURLEncoding.EncodeToString([]byte(`{"user_id":"u"}`)) + ":1x:y")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "缺少 application_id")
}

// TestToChatRecordsMapsUpstreamFields 上游私有字段名在适配层被吸收为项目词汇。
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

// TestToChatRecordsEmptyStaysEmpty 空输入返回空切片而非 nil，便于直接序列化。
func TestToChatRecordsEmptyStaysEmpty(t *testing.T) {
	records := toChatRecords(nil)

	require.NotNil(t, records)
	assert.Empty(t, records)
}

// TestDpaiSessionExpiredContract 每个使用 token 的方法都必须把上游 401 归一为会话失效哨兵。
// 漏掉一处会让 application 层的重认证静默失效，故在 seam 契约层逐一钉住。
func TestDpaiSessionExpiredContract(t *testing.T) {
	cases := []struct {
		name string
		call func(c *DpaiClient) error
	}{
		{"OpenConversation", func(c *DpaiClient) error {
			_, err := c.OpenConversation(context.Background(), "tok")
			return err
		}},
		{"ChatMessage", func(c *DpaiClient) error {
			_, err := c.ChatMessage(context.Background(), "tok", "conv", "hi")
			return err
		}},
		{"ChatMessageStream", func(c *DpaiClient) error {
			return c.ChatMessageStream(context.Background(), "tok", "conv", "hi", func(dpaiDomain.Chunk) bool { return true })
		}},
		{"ChatRecords", func(c *DpaiClient) error {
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

			require.ErrorIs(t, tc.call(newDpaiClient(srv)), dpaiDomain.ErrUnauthorized)
		})
	}
}

// TestDpaiAuthenticateIsNotSessionExpired Authenticate 校验的是站点 access_token，
// 不代表用户会话失效，不能归一为哨兵（否则 application 会反复重试）。
func TestDpaiAuthenticateIsNotSessionExpired(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)

	_, err := newDpaiClient(srv).Authenticate(context.Background())

	require.Error(t, err)
	assert.NotErrorIs(t, err, dpaiDomain.ErrUnauthorized)
}

// upstreamSSE 上游原始分块（含 node_* 等内部字段，解析时应被忽略）。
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
	err := newDpaiClient(srv).ChatMessageStream(context.Background(), "tok-1", "conv-1", "hi", func(chunk dpaiDomain.Chunk) bool {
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

	err := newDpaiClient(srv).ChatMessageStream(context.Background(), "tok-1", "conv-1", "hi", func(dpaiDomain.Chunk) bool { return true })

	require.ErrorIs(t, err, dpaiDomain.ErrUnauthorized)
}

// TestScanDpaiChatStreamRejectsStreamWithoutEndMarker 读到 EOF 却没有终止标记 = 流被截断。
// 契约由 adapter 独占，消费者不再各自兜底。
func TestScanDpaiChatStreamRejectsStreamWithoutEndMarker(t *testing.T) {
	err := scanDpaiChatStream(strings.NewReader("data: {\"content\":\"半\"}\n\n"), func(dpaiDomain.Chunk) bool { return true })

	require.ErrorIs(t, err, dpaiDomain.ErrStreamIncomplete)
}

// TestScanDpaiChatStreamAllowsEarlyStopWithoutEndMarker 调用方主动停止不算流不完整。
func TestScanDpaiChatStreamAllowsEarlyStopWithoutEndMarker(t *testing.T) {
	err := scanDpaiChatStream(strings.NewReader("data: {\"content\":\"a\"}\n\n"), func(dpaiDomain.Chunk) bool { return false })

	require.NoError(t, err)
}

// newTestCredentials 构造指向测试 server 的站点凭据解析器。
func newTestSiteCredentials(srv *httptest.Server, accessToken, appID string) *dpaiCredentials {
	return newDpaiCredentials(resty.New().SetBaseURL(srv.URL), accessToken, appID)
}

// TestDpaiCredentialsAccessTokenCachesDiscovery 站点探测只做一次。
func TestDpaiCredentialsAccessTokenCachesDiscovery(t *testing.T) {
	var hits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		http.Redirect(w, r, "/ui/chat/discovered", http.StatusFound)
	}))
	t.Cleanup(srv.Close)

	creds := newTestSiteCredentials(srv, "", "")
	first, err := creds.AccessToken(context.Background())
	require.NoError(t, err)
	second, err := creds.AccessToken(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "discovered", first)
	assert.Equal(t, first, second)
	assert.Equal(t, int64(1), hits.Load(), "站点探测结果应被缓存")
}

// TestDpaiCredentialsAccessTokenDiscoveryFailureIsRetried 失败不写缓存，下次可重试。
func TestDpaiCredentialsAccessTokenDiscoveryFailureIsRetried(t *testing.T) {
	var hits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("<html></html>"))
			return
		}
		http.Redirect(w, r, "/ui/chat/discovered", http.StatusFound)
	}))
	t.Cleanup(srv.Close)

	creds := newTestSiteCredentials(srv, "", "")
	_, err := creds.AccessToken(context.Background())
	require.Error(t, err)

	token, err := creds.AccessToken(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "discovered", token)
	assert.Equal(t, int64(2), hits.Load())
}

// TestDpaiCredentialsConfiguredValuesWin 显式配置优先，且不触发任何探测。
func TestDpaiCredentialsConfiguredValuesWin(t *testing.T) {
	var hits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)

	creds := newTestSiteCredentials(srv, "acc-1", "app-1")
	token, err := creds.AccessToken(context.Background())
	require.NoError(t, err)
	appID, err := creds.ApplicationID("whatever:1:2")

	require.NoError(t, err)
	assert.Equal(t, "acc-1", token)
	assert.Equal(t, "app-1", appID)
	assert.Zero(t, hits.Load())
}

// TestDpaiCredentialsApplicationIDFromToken 未配置时从签名 token 解析并缓存。
func TestDpaiCredentialsApplicationIDFromToken(t *testing.T) {
	creds := newTestSiteCredentials(httptest.NewServer(http.NotFoundHandler()), "", "")
	token := dpaiSignedToken(t, "app-from-token")

	first, err := creds.ApplicationID(token)
	require.NoError(t, err)
	second, err := creds.ApplicationID("broken") // 命中缓存，不再解析

	require.NoError(t, err)
	assert.Equal(t, "app-from-token", first)
	assert.Equal(t, first, second)
}

// TestNewDpaiCredentialsUsesRestyClientTransport 站点探测复用 resty 的 transport 与 baseURL。
func TestNewDpaiCredentialsUsesRestyClientTransport(t *testing.T) {
	transport := &http.Transport{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/", r.URL.Path)
		http.Redirect(w, r, "/ui/chat/from-base", http.StatusFound)
	}))
	t.Cleanup(srv.Close)
	client := resty.New().SetTransport(transport).SetBaseURL(srv.URL)

	creds := newDpaiCredentials(client, "", "")
	token, err := creds.AccessToken(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "from-base", token)
	assert.Same(t, transport, creds.transport)
}
