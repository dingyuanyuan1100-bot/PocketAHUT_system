package client

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/domye/campus/pkg/constants"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newRoutingTransport 构造将所有出站连接重定向到 srv 的 http.Transport。
// 用于测试硬编码域名的客户端（resty 请求仍按原 URL 发出，但实际连接落在测试 server 上）。
// 支持并发调用：transport 本身可复用，测试结束时关闭空闲连接。
func newRoutingTransport(t *testing.T, srv *httptest.Server) *http.Transport {
	t.Helper()
	addr := srv.Listener.Addr().String()
	tr := &http.Transport{
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, network, addr)
		},
	}
	if srv.TLS != nil {
		tr.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	}
	t.Cleanup(tr.CloseIdleConnections)
	return tr
}

// newJwxtTestServer 构造模拟 jwxt 教务系统的 httptest server。
// loginMode 控制登录接口响应：success=302 跳 xsMain 并发 cookie；loginPage=返回登录页；plain=普通页。
func newJwxtTestServer(t *testing.T, loginMode string, loginHits *atomic.Int64) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/jsxsd/xk/LoginToXk":
			if loginHits != nil {
				loginHits.Add(1)
			}
			switch loginMode {
			case "loginPage":
				w.Header().Set("Content-Type", "text/html")
				_, _ = w.Write([]byte("<html><title>登录</title></html>"))
			case "plain":
				w.Header().Set("Content-Type", "text/html")
				_, _ = w.Write([]byte("<html>ok</html>"))
			default: // success
				http.SetCookie(w, &http.Cookie{Name: "JSESSIONID", Value: "sess-123", Path: "/"})
				w.Header().Set("Location", "/jsxsd/xsMain.jsp")
				w.WriteHeader(http.StatusFound)
			}
		case "/jsxsd/xsMain.jsp":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<html>主界面</html>"))
		case "/jsxsd/logout":
			w.WriteHeader(http.StatusOK)
		default:
			http.SetCookie(w, &http.Cookie{Name: "JSESSIONID", Value: "sess-456", Path: "/"})
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<html>data</html>"))
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// newJwxtClient 构造指向测试 server 的 JwxtClient（路由 transport + 清除环境代理）。
func newJwxtClient(t *testing.T, srv *httptest.Server) *JwxtClient {
	t.Helper()
	t.Setenv("CLIENT_HTTP_PROXY", "")
	return NewJwxtClient(newRoutingTransport(t, srv), "")
}

// TestJwxtLoginSuccessExtractsSession 登录成功：302 跳 xsMain 后从 cookie jar 提取 JSESSIONID。
func TestJwxtLoginSuccessExtractsSession(t *testing.T) {
	srv := newJwxtTestServer(t, "success", nil)
	c := newJwxtClient(t, srv)

	cookies, err := c.JwxtLogin(context.Background(), "20260001", "secret")

	require.NoError(t, err)
	assert.Equal(t, "sess-123", cookies["JSESSIONID"])
}

// TestJwxtLoginRetriesTwiceThenFails 登录页重复出现时最多重试 2 次后报错。
func TestJwxtLoginRetriesTwiceThenFails(t *testing.T) {
	var hits atomic.Int64
	srv := newJwxtTestServer(t, "loginPage", &hits)
	c := newJwxtClient(t, srv)

	_, err := c.JwxtLogin(context.Background(), "20260001", "secret")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "多次登录失败")
	assert.Equal(t, int64(2), hits.Load())
}

// TestJwxtLoginErrorOnUnexpectedStatus 响应既非登录页也非 xsMain 时按状态码报错。
func TestJwxtLoginErrorOnUnexpectedStatus(t *testing.T) {
	srv := newJwxtTestServer(t, "plain", nil)
	c := newJwxtClient(t, srv)

	_, err := c.JwxtLogin(context.Background(), "20260001", "secret")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "登录异常: 200")
}

// TestJwxtLoginNoSessionAfterRetry 首次登录页重试、二次无 session 时返回未获取 session。
func TestJwxtLoginNoSessionAfterRetry(t *testing.T) {
	var count atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/jsxsd/xk/LoginToXk" {
			if count.Add(1) == 1 {
				w.Header().Set("Content-Type", "text/html")
				_, _ = w.Write([]byte("<html><title>登录</title></html>"))
				return
			}
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<html>welcome</html>"))
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	c := newJwxtClient(t, srv)

	_, err := c.JwxtLogin(context.Background(), "20260001", "secret")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "未获取到 session")
}

// TestJwxtDoRequestReturnsBodyAndNewSession doDirect GET 返回响应体与响应头中的新 JSESSIONID。
func TestJwxtDoRequestReturnsBodyAndNewSession(t *testing.T) {
	srv := newJwxtTestServer(t, "success", nil)
	c := newJwxtClient(t, srv)

	body, session, err := c.DoRequest(context.Background(), map[string]string{"JSESSIONID": "old"}, "GET", "/score", map[string]string{"k": "v"})

	require.NoError(t, err)
	assert.Equal(t, "<html>data</html>", string(body))
	assert.Equal(t, "sess-456", session)
}

// TestJwxtDoRequestUnsupportedMethod 不支持的 HTTP 方法直接返回错误。
func TestJwxtDoRequestUnsupportedMethod(t *testing.T) {
	srv := newJwxtTestServer(t, "success", nil)
	c := newJwxtClient(t, srv)

	_, _, err := c.DoRequest(context.Background(), nil, "PUT", "/score", nil)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "不支持的请求方法")
}

// TestJwxtLogout 登出请求无错误。
func TestJwxtLogout(t *testing.T) {
	srv := newJwxtTestServer(t, "success", nil)
	c := newJwxtClient(t, srv)

	err := c.Logout(context.Background(), map[string]string{"JSESSIONID": "sess-123"})

	require.NoError(t, err)
	_ = constants.JwxtBaseURL // 保持常量引用，防误删编译
}

// TestJwxtDoRequestTimeout 请求超时返回错误（覆盖 resty 错误上抛分支）。
func TestJwxtDoRequestTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	tr := newRoutingTransport(t, srv)
	c := &JwxtClient{
		httpClient: newTestRestyClient(constants.JwxtBaseURL).SetTransport(tr).SetTimeout(5 * time.Millisecond),
		transport:  tr,
	}

	_, _, err := c.DoRequest(context.Background(), nil, "GET", "/slow", nil)

	require.Error(t, err)
}
