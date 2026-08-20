package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/domye/campus/internal/testutil"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newVpnCasTestServer 构造模拟 VPN 网关（CAS 登录 + SSO 回调）的 HTTPS 测试 server。
// mode 控制登录提交响应：success=302+ticket cookie；noExecution=登录页无 execution；captcha=验证码；badCreds=账号密码错误；noTicket=302 但不下发 ticket cookie。
func newVpnCasTestServer(t *testing.T, mode string) *httptest.Server {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/cas/login"):
			if r.Method == http.MethodPost {
				switch mode {
				case "captcha":
					w.Header().Set("Content-Type", "text/html")
					_, _ = w.Write([]byte(`<html><input name="captcha"><div id="captchaDiv"><img src="cap.png"></div></html>`))
				case "badCreds":
					w.Header().Set("Content-Type", "text/html")
					_, _ = w.Write([]byte(`<html><script>errors = ["账号或密码错误"];</script></html>`))
				case "noTicket":
					w.Header().Set("Location", "https://vpncas.ahut.edu.cn/login?ticket=ST-123")
					w.WriteHeader(http.StatusFound)
				default: // success
					http.SetCookie(w, &http.Cookie{Name: "wengine_vpn_ticket_cas", Value: "ticket-xyz", Path: "/"})
					w.Header().Set("Location", "https://vpncas.ahut.edu.cn/login?ticket=ST-123&cas_login=true")
					w.WriteHeader(http.StatusFound)
				}
				return
			}
			if mode == "noExecution" {
				w.Header().Set("Content-Type", "text/html")
				_, _ = w.Write([]byte("<html><form></form></html>"))
				return
			}
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<html><form><input name="execution" value="EXEC123"/><input name="username"/><input name="password"/></form></html>`))
		case r.URL.Path == "/login":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<html>sso callback ok</html>"))
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// newVpnCasTestClient 构造指向测试 server 的 VpnCasClient（login/getLocation 场景走路由 transport）。
func newVpnCasTestClient(t *testing.T, srv *httptest.Server) *VpnCasClient {
	t.Helper()
	tr := testutil.NewRoutingTransport(t, srv)
	return &VpnCasClient{
		BaseClient: NewBaseClient(resty.New().SetTransport(tr).SetTimeout(10 * time.Second)),
		locationClient: &http.Client{
			Timeout:       vpnLocationTimeout,
			Transport:     tr,
			CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse },
		},
		transport: tr,
	}
}

// TestVpnCasLoginFlowSuccess 完整 CAS 登录链：提取 execution → 提交 → 跟随 302 → 拿到 ticket cookie，并兜底上游 IP。
func TestVpnCasLoginFlowSuccess(t *testing.T) {
	srv := newVpnCasTestServer(t, "success")
	c := newVpnCasTestClient(t, srv)

	cookies, err := c.LoginFlow(context.Background(), "20260001", "secret")

	require.NoError(t, err)
	assert.Equal(t, "ticket-xyz", cookies["wengine_vpn_ticket_cas"])
	assert.Equal(t, VpnUpstreamIPDefault, cookies["wrdvpn_upstream_ip"])
	assert.Equal(t, "0", cookies["show_vpn"])
}

// TestVpnCasLoginFlowExecutionParseError 登录页缺少 execution token 时报错。
func TestVpnCasLoginFlowExecutionParseError(t *testing.T) {
	srv := newVpnCasTestServer(t, "noExecution")
	c := newVpnCasTestClient(t, srv)

	_, err := c.LoginFlow(context.Background(), "20260001", "secret")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "无法从登录页提取 execution token")
}

// TestVpnCasLoginFlowCaptchaRequired 登录页出现可见验证码时返回 ErrCaptchaRequired。
func TestVpnCasLoginFlowCaptchaRequired(t *testing.T) {
	srv := newVpnCasTestServer(t, "captcha")
	c := newVpnCasTestClient(t, srv)

	_, err := c.LoginFlow(context.Background(), "20260001", "secret")

	require.ErrorIs(t, err, ErrCaptchaRequired)
}

// TestVpnCasLoginFlowBadCredentials 账号密码错误时透传 CAS 错误消息。
func TestVpnCasLoginFlowBadCredentials(t *testing.T) {
	srv := newVpnCasTestServer(t, "badCreds")
	c := newVpnCasTestClient(t, srv)

	_, err := c.LoginFlow(context.Background(), "20260001", "wrong")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "CAS 登录失败: 账号或密码错误")
}

// TestVpnCasLoginFlowNoTicketCookie 302 有 ticket 但未下发 ticket cookie 时报错。
func TestVpnCasLoginFlowNoTicketCookie(t *testing.T) {
	srv := newVpnCasTestServer(t, "noTicket")
	c := newVpnCasTestClient(t, srv)

	_, err := c.LoginFlow(context.Background(), "20260001", "secret")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "登录成功但未获取到智慧校园 ticket cookie")
}

// TestVpnCasCookieSyncRequest 携带 cookies/Referer/查询参数并回传原始响应体。
func TestVpnCasCookieSyncRequest(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/wengine-vpn/cookie", r.URL.Path)
		q := r.URL.Query()
		assert.Equal(t, "get", q.Get("method"))
		assert.Equal(t, "jwxt.ahut.edu.cn", q.Get("host"))
		assert.Equal(t, "http", q.Get("scheme"))
		assert.Equal(t, "/jsxsd/xsMain.jsp", q.Get("path"))
		assert.NotEmpty(t, q.Get("vpn_timestamp"))
		assert.Equal(t, vpncasDomain.VpnCasBaseURL+"/", r.Header.Get("Referer"))
		cookie, err := r.Cookie("SID")
		require.NoError(t, err)
		assert.Equal(t, "sess-1", cookie.Value)
		_, _ = w.Write([]byte("JSESSIONID=abc"))
	}))
	t.Cleanup(srv.Close)
	c := newVpnCasTestClient(t, srv)

	body, err := c.CookieSyncRequest(context.Background(), map[string]string{"SID": "sess-1"}, "jwxt.ahut.edu.cn", "http", "/jsxsd/xsMain.jsp")

	require.NoError(t, err)
	assert.Equal(t, "JSESSIONID=abc", string(body))
}

// TestVpnCasProxyRequestGet 代理 GET：构造 Referer、携带 cookies 与查询参数。
func TestVpnCasProxyRequestGet(t *testing.T) {
	hash := vpncasDomain.VpnHashMapping["jwxt"].Hash
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Contains(t, r.URL.Path, "/jsxsd/xsMain.jsp")
		assert.Equal(t, "1", r.URL.Query().Get("page"))
		assert.Equal(t, vpncasDomain.VpnCasBaseURL+"/http/"+hash+"/", r.Header.Get("Referer"))
		cookie, err := r.Cookie("SID")
		require.NoError(t, err)
		assert.Equal(t, "sess-1", cookie.Value)
		_, _ = w.Write([]byte("<html>main</html>"))
	}))
	t.Cleanup(srv.Close)
	c := newVpnCasTestClient(t, srv)

	vpnURL := vpncasDomain.BuildVpnURL("jwxt.ahut.edu.cn", "/jsxsd/xsMain.jsp", "http") + "?page=1"
	body, err := c.ProxyRequest(context.Background(), "GET", vpnURL, map[string]string{"SID": "sess-1"}, nil, nil)

	require.NoError(t, err)
	assert.Equal(t, "<html>main</html>", string(body))
}

// TestVpnCasProxyRequestPostForm 代理 POST：表单编码 body 与 Content-Type。
func TestVpnCasProxyRequestPostForm(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, r.ParseForm())
		assert.Equal(t, "GET", r.Form.Get("method"))
		assert.Equal(t, "cjcx", r.Form.Get("cmd"))
		assert.Contains(t, r.Header.Get("Content-Type"), "application/x-www-form-urlencoded")
		_, _ = w.Write([]byte(`{"code":0}`))
	}))
	t.Cleanup(srv.Close)
	c := newVpnCasTestClient(t, srv)

	vpnURL := vpncasDomain.BuildVpnURL("jwxt.ahut.edu.cn", "/jsxsd/kscj/cjcx_list", "http")
	body, err := c.ProxyRequest(context.Background(), "POST", vpnURL, map[string]string{"SID": "sess-1"}, map[string]string{"method": "GET", "cmd": "cjcx"}, nil)

	require.NoError(t, err)
	assert.Equal(t, `{"code":0}`, string(body))
}

// TestVpnCasProxyRequestUnsupportedMethod 不支持的请求方法返回错误。
func TestVpnCasProxyRequestUnsupportedMethod(t *testing.T) {
	srv := newVpnCasTestServer(t, "success")
	c := newVpnCasTestClient(t, srv)

	_, err := c.ProxyRequest(context.Background(), "DELETE", "https://vpncas.ahut.edu.cn/x", nil, nil, nil)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "不支持的请求方法")
}

// TestVpnCasTriggerSession 触发会话初始化（fire-and-forget）实际发出请求。
func TestVpnCasTriggerSession(t *testing.T) {
	hit := make(chan struct{}, 1)
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/https/"+vpncasDomain.VpnHashMapping["cas"].Hash+"/", r.URL.Path)
		hit <- struct{}{}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	c := newVpnCasTestClient(t, srv)

	c.TriggerSession(context.Background(), map[string]string{"SID": "sess-1"}, "cas.paas.ahut.edu.cn", "https")

	select {
	case <-hit:
	case <-time.After(2 * time.Second):
		t.Fatal("未触发会话初始化请求")
	}
}

// TestVpnCasGetLocation 不跟随重定向，直接返回响应头 Location。
func TestVpnCasGetLocation(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "https://vpncas.ahut.edu.cn/login?ticket=ST-9")
		w.WriteHeader(http.StatusFound)
	}))
	t.Cleanup(srv.Close)
	c := newVpnCasTestClient(t, srv)

	loc, err := c.GetLocation(context.Background(), map[string]string{"SID": "sess-1"}, "https://vpncas.ahut.edu.cn/cas/login?service=x")

	require.NoError(t, err)
	assert.Equal(t, "https://vpncas.ahut.edu.cn/login?ticket=ST-9", loc)
}

// TestVpnCasGetVpnBaseURL 返回 VPN 网关基础地址常量。
func TestVpnCasGetVpnBaseURL(t *testing.T) {
	c := newVpnCasTestClient(t, newVpnCasTestServer(t, "success"))
	assert.Equal(t, vpncasDomain.VpnCasBaseURL, c.GetVpnBaseURL())
}
