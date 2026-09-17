package client

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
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

// newDpaiClient 构造显式配置了 access_token / app_id 的客户端。
func newDpaiClient(srv *httptest.Server) *DpaiClient {
	return NewDpaiClient(&http.Transport{}, "", srv.URL, "acc-1", "app-1")
}

// newAutoDpaiClient 构造两者都留空的客户端（走自动发现）。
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
	assert.Equal(t, "hi", records[0].ProblemText)
	assert.Equal(t, "yo", records[0].AnswerText)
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
