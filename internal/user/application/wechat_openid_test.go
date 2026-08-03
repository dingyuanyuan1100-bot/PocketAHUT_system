package application

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/require"
)

// withTestWechatClient 临时将包级微信客户端替换为指向测试 server 的实例。
// 设计原因：GetWeChatOpenID 使用包级单例便于生产零配置；测试通过替换注入 httptest server。
func withTestWechatClient(t *testing.T, serverURL string, fn func()) {
	t.Helper()
	orig := wechatHTTPClient
	wechatHTTPClient = resty.New().SetBaseURL(serverURL).SetTimeout(5 * time.Second)
	defer func() { wechatHTTPClient = orig }()
	fn()
}

func TestGetWeChatOpenIDSendsCodeAndParsesSession(t *testing.T) {
	var gotQuery url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/sns/jscode2session", r.URL.Path)
		gotQuery = r.URL.Query()
		require.Equal(t, "app-id", gotQuery.Get("appid"))
		require.Equal(t, "app-secret", gotQuery.Get("secret"))
		require.Equal(t, "login-code", gotQuery.Get("js_code"))
		require.Equal(t, "authorization_code", gotQuery.Get("grant_type"))
		// 微信真实响应的 Content-Type 是 text/plain（body 为 JSON 文本），
		// resty SetResult 只解析 JSON/XML content-type，必须手动 Unmarshal。
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte(`{"openid":"open-id-1","session_key":"session-key-1","unionid":"union-id-1","errcode":0,"errmsg":"ok"}`))
	}))
	defer server.Close()

	weChatConfig = WeChatMiniConfig{AppID: "app-id", AppSecret: "app-secret"}
	withTestWechatClient(t, server.URL, func() {
		result, err := GetWeChatOpenID("login-code")

		require.NoError(t, err)
		require.Equal(t, "open-id-1", result.OpenID)
		require.Equal(t, "session-key-1", result.SessionKey)
		require.Equal(t, "union-id-1", result.UnionID)
	})
}

func TestGetWeChatOpenIDReturnsErrorForWeChatBusinessError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 与真实微信一致：text/plain + JSON body
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte(`{"errcode":40029,"errmsg":"invalid code"}`))
	}))
	defer server.Close()

	weChatConfig = WeChatMiniConfig{AppID: "app-id", AppSecret: "app-secret"}
	withTestWechatClient(t, server.URL, func() {
		result, err := GetWeChatOpenID("bad-code")

		require.Nil(t, result)
		require.ErrorContains(t, err, "invalid code")
		require.ErrorContains(t, err, "40029")
	})
}

func TestGetWeChatOpenIDReturnsErrorWhenConfigMissing(t *testing.T) {
	weChatConfig = WeChatMiniConfig{}

	_, err := GetWeChatOpenID("code")

	require.ErrorContains(t, err, "配置未设置")
}
