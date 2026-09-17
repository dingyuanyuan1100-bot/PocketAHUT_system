package application

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	jwxtDomain "github.com/domye/campus/internal/jwxt/domain"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/pkg/apperror"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
)

// ---------- 测试替身 ----------

// flowGatewayStub 可编程 VPN 网关替身：按需注入登录/代理/同步/302 行为，并统计调用次数。
// 支持并发调用（计数器用互斥锁保护）。
type flowGatewayStub struct {
	mu           sync.Mutex
	loginFunc    func(ctx context.Context, account, password string) (map[string]string, error)
	proxyFunc    func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error)
	syncFunc     func(ctx context.Context, cookies map[string]string, host, scheme, path string) ([]byte, error)
	locationFunc func(ctx context.Context, cookies map[string]string, url string) (string, error)

	loginCount   int
	proxyCount   int
	syncCount    int
	triggerCount int
}

func (g *flowGatewayStub) LoginFlow(ctx context.Context, account, password string) (map[string]string, error) {
	g.mu.Lock()
	g.loginCount++
	g.mu.Unlock()
	if g.loginFunc != nil {
		return g.loginFunc(ctx, account, password)
	}
	return nil, nil
}

func (g *flowGatewayStub) CookieSyncRequest(ctx context.Context, cookies map[string]string, host, scheme, path string) ([]byte, error) {
	g.mu.Lock()
	g.syncCount++
	g.mu.Unlock()
	if g.syncFunc != nil {
		return g.syncFunc(ctx, cookies, host, scheme, path)
	}
	return nil, nil
}

func (g *flowGatewayStub) ProxyRequest(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
	g.mu.Lock()
	g.proxyCount++
	g.mu.Unlock()
	if g.proxyFunc != nil {
		return g.proxyFunc(ctx, method, url, cookies, form, headers)
	}
	return nil, nil
}

func (g *flowGatewayStub) TriggerSession(context.Context, map[string]string, string, string) {
	g.mu.Lock()
	g.triggerCount++
	g.mu.Unlock()
}

func (g *flowGatewayStub) GetLocation(ctx context.Context, cookies map[string]string, url string) (string, error) {
	if g.locationFunc != nil {
		return g.locationFunc(ctx, cookies, url)
	}
	return "", nil
}

var _ vpncasApp.VpnCasGateway = (*flowGatewayStub)(nil)

// memSysCredRepo 内存凭证仓库，模拟 Redis SysCredentialRepo 的 Token/UpdatedAt 语义。
type memSysCredRepo struct {
	mu    sync.Mutex
	store map[string]*extSysUserCache.SysCredential
}

func newMemSysCredRepo() *memSysCredRepo {
	return &memSysCredRepo{store: make(map[string]*extSysUserCache.SysCredential)}
}

func (m *memSysCredRepo) key(userID, sysCode string) string { return userID + "|" + sysCode }

func (m *memSysCredRepo) Get(_ context.Context, userID, sysCode string) (*extSysUserCache.SysCredential, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.store[m.key(userID, sysCode)]
	if !ok {
		return nil, nil
	}
	cp := *c
	return &cp, nil
}

func (m *memSysCredRepo) All(_ context.Context, userID string) (extSysUserCache.SysCredentials, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(extSysUserCache.SysCredentials)
	for k, v := range m.store {
		if rest, ok := strings.CutPrefix(k, userID+"|"); ok {
			out[rest] = v
		}
	}
	return out, nil
}

func (m *memSysCredRepo) Set(_ context.Context, userID, sysCode, token string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.store[m.key(userID, sysCode)]
	if !ok {
		c = &extSysUserCache.SysCredential{}
		m.store[m.key(userID, sysCode)] = c
	}
	c.Token = token
	c.UpdatedAt = time.Now().Unix()
	return nil
}

func (m *memSysCredRepo) Delete(_ context.Context, userID, sysCode string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.store, m.key(userID, sysCode))
	return nil
}

func (m *memSysCredRepo) GetElectricityCredential(context.Context) (map[string]string, error) {
	return nil, nil
}

func (m *memSysCredRepo) SetElectricityCredential(context.Context, map[string]string) error {
	return nil
}

// inject 直接写入凭证（测试构造历史 UpdatedAt 等场景）。
func (m *memSysCredRepo) inject(userID, sysCode string, c *extSysUserCache.SysCredential) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.store[m.key(userID, sysCode)] = c
}

var _ extSysUserCache.SysCredentialRepoInterface = (*memSysCredRepo)(nil)

// newTestVPNService 用真实构造器组装 VPN core，并返回 jwxt 适配器。
func newTestVPNService(stub vpncasApp.VpnCasGateway, repo extSysUserCache.SysCredentialRepoInterface) (*vpncasApp.Service, *JwxtAdapter) {
	svc := vpncasApp.NewService(stub, nil, nil, repo)
	return svc, NewJwxtAdapter(svc)
}

const (
	testVpnCookieKey     = "wengine_vpn_ticket_test"
	testVPNSessionCookie = `{"wengine_vpn_ticket_test":"ticket-abc"}`
)

func validVPNCookies() map[string]string {
	return map[string]string{testVpnCookieKey: "ticket-abc"}
}

// vpnLoginPageBody VPN 登录页样本（IsVpnLoginPage 判定特征）
func vpnLoginPageBody() []byte {
	return []byte(`<html><input name="execution" value="x"><input name="username"><input name="password"></html>`)
}

// jwxtLoggedInBody jwxt 已登录主框架样本（isJwxtLoggedInBody 判定特征）
func jwxtLoggedInBody() []byte {
	return []byte(`<html><title>教学一体化服务平台</title><frameset><frame src="/jsxsd/framework/xsMain.jsp"></frameset></html>`)
}

// queueSync 顺序出队的 CookieSyncRequest 响应构造器。
func queueSync(resps ...[]byte) func(ctx context.Context, cookies map[string]string, host, scheme, path string) ([]byte, error) {
	var idx int
	return func(ctx context.Context, cookies map[string]string, host, scheme, path string) ([]byte, error) {
		if idx >= len(resps) {
			idx = len(resps) - 1
		}
		b := resps[idx]
		idx++
		return b, nil
	}
}

func appErrCode(err error) apperror.ErrorCode {
	var ae *apperror.AppError
	if errors.As(err, &ae) {
		return ae.Code
	}
	return ""
}

func syntheticJWTFixture() string {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS512","typ":"JWT"}`))
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"aud":"synthetic-test","exp":4102444800}`))
	signature := base64.RawURLEncoding.EncodeToString([]byte("synthetic-signature-not-a-secret"))
	return header + "." + payload + "." + signature
}

// ---------- 纯函数：SSO/表单/工具 ----------

func TestIsJwxtLoggedInBody(t *testing.T) {
	tests := []struct {
		name string
		body string
		want bool
	}{
		{
			name: "已登录主框架页",
			body: `<html><title>教学一体化服务平台</title><iframe src="/jsxsd/framework/xsMain_new.jsp"></iframe></html>`,
			want: true,
		},
		{
			name: "已登录含 xsMain.jsp",
			body: `<html><title>教学一体化服务平台</title><iframe src="/jsxsd/framework/xsMain.jsp"></iframe></html>`,
			want: true,
		},
		{
			name: "登录页",
			body: `<html><title>登录</title><form><input name="userAccount"></form></html>`,
			want: false,
		},
		{
			name: "空响应",
			body: ``,
			want: false,
		},
		{
			name: "普通页面(无特征)",
			body: `<html><body>hello</body></html>`,
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isJwxtLoggedInBody([]byte(tt.body)); got != tt.want {
				t.Errorf("isJwxtLoggedInBody() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestJwxtAppTokenRe 验证 loginSso 返回 HTML 中 token 提取逻辑。
// 使用运行时生成的 synthetic JWT，避免把抓取到的真实形态 credential fixture 固化进仓库。
func TestJwxtAppTokenRe(t *testing.T) {
	want := syntheticJWTFixture()
	sample := `<script>
var __vpn_hostname_data = "vpncas.ahut.edu.cn";
</script>
<script src="/wengine-vpn/js/main.js?ver=synthetic" charset="utf-8"></script> <script language='javascript'>vpn_eval((function(){
window.location.href='//jwxtapp.ahut.edu.cn/sjd/#/casLogin?token=` + want + `&userType=2&toMenu=null&ywid=null&toParamId=null'

}
).toString().slice(12, -2),"");</script>`

	m := jwxtAppTokenRe.FindStringSubmatch(sample)
	if len(m) < 2 {
		t.Fatal("未提取到 token")
	}
	if m[1] != want {
		t.Errorf("token 提取错误\ngot  %s\nwant %s", m[1], want)
	}
}

func TestJwxtAppTokenReRejectsLoginPage(t *testing.T) {
	tests := []string{
		`<html><title>Login - 安徽工业大学</title></html>`, // CAS 登录页(未登录)
		``,
		`<html>普通页面</html>`,
	}
	for _, body := range tests {
		if m := jwxtAppTokenRe.FindStringSubmatch(body); len(m) >= 2 {
			t.Errorf("不应提取到 token: %s", body[:min(len(body), 40)])
		}
	}
}

func TestIsJwxtAppUnauthorized(t *testing.T) {
	tests := []struct {
		name string
		body string
		want bool
	}{
		{name: "token 失效", body: `{"code":"401","Msg":"非法访问：/FindSch_Int","data":""}`, want: true},
		{name: "正常响应", body: `{"code":"1","Msg":"success","data":[]}`, want: false},
		{name: "非 JSON", body: `not json`, want: false},
		{name: "空响应", body: ``, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isJwxtAppUnauthorized([]byte(tt.body)); got != tt.want {
				t.Errorf("isJwxtAppUnauthorized() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMergeCookieMaps(t *testing.T) {
	a := map[string]string{"JSESSIONID": "abc", "keep": "1"}
	b := map[string]string{"SERVERID_jwxt": "pc121"}
	c := map[string]string{"JSESSIONID": "def"}

	got := mergeCookieMaps(a, b, c)
	if got["JSESSIONID"] != "def" {
		t.Errorf("后者应覆盖前者: got %q", got["JSESSIONID"])
	}
	if got["SERVERID_jwxt"] != "pc121" {
		t.Errorf("应包含 b 的键: got %q", got["SERVERID_jwxt"])
	}
	if got["keep"] != "1" {
		t.Errorf("应保留 a 的键: got %q", got["keep"])
	}
}

// ---------- loginViaSSO ----------

func TestLoginViaSSOSuccess(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{
		syncFunc: queueSync([]byte("JSESSIONID=pre; SERVERID=pc"), []byte("JSESSIONID=post")),
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			return jwxtLoggedInBody(), nil
		},
	}
	_, adapter := newTestVPNService(stub, repo)

	got, err := adapter.loginViaSSO(context.Background(), "vpnU", "vpnU", "vpnP", validVPNCookies())
	if err != nil {
		t.Fatalf("loginViaSSO err: %v", err)
	}
	if got["JSESSIONID"] != "post" {
		t.Errorf("SSO 成功应返回 post-auth 会话, got %v", got)
	}
	if stub.syncCount != 2 {
		t.Errorf("SSO 应 pre+post 各同步一次, syncCount=%d", stub.syncCount)
	}
}

func TestLoginViaSSOFailsOnLoginPage(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			return []byte(`<html><title>登录</title></html>`), nil
		},
	}
	_, adapter := newTestVPNService(stub, repo)

	if _, err := adapter.loginViaSSO(context.Background(), "vpnU", "vpnU", "vpnP", validVPNCookies()); err == nil {
		t.Fatal("SSO 未生效应返回错误")
	}
}

func TestLoginViaSSOProxyError(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			return nil, errors.New("upstream down")
		},
	}
	_, adapter := newTestVPNService(stub, repo)

	if _, err := adapter.loginViaSSO(context.Background(), "vpnU", "vpnU", "vpnP", validVPNCookies()); err == nil {
		t.Fatal("SSO 触发请求失败应向上返回错误")
	}
}

// TestLoginViaSSOReloginOnCASLoginPage 回归：SSO 探测命中 CAS 登录页（VPN ticket 仍有效但
// CAS 会话已失效）时必须强制重登后重试一次 —— 否则免密路径对无教务密码的用户永久失效，
// 生产日志只能看到笼统的「SSO 自动登录未生效」。
func TestLoginViaSSOReloginOnCASLoginPage(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	var mu sync.Mutex
	probes := 0
	stub := &flowGatewayStub{
		loginFunc: func(context.Context, string, string) (map[string]string, error) {
			return validVPNCookies(), nil
		},
		syncFunc: queueSync([]byte("JSESSIONID=pre"), []byte("JSESSIONID=post")),
		proxyFunc: func(context.Context, string, string, map[string]string, map[string]string, map[string]string) ([]byte, error) {
			mu.Lock()
			probes++
			n := probes
			mu.Unlock()
			if n == 1 {
				return vpnLoginPageBody(), nil // CAS 登录页：CAS 会话失效
			}
			return jwxtLoggedInBody(), nil
		},
	}
	_, adapter := newTestVPNService(stub, repo)

	got, err := adapter.loginViaSSO(context.Background(), "vpnU", "vpnU", "vpnP", validVPNCookies())
	if err != nil {
		t.Fatalf("命中 CAS 登录页应重登后重试成功, err=%v", err)
	}
	if got["JSESSIONID"] != "post" {
		t.Errorf("重试成功后应返回 post-auth 会话, got %v", got)
	}
	if stub.loginCount != 1 {
		t.Errorf("应强制重登一次, loginCount=%d", stub.loginCount)
	}
	if probes != 2 {
		t.Errorf("应重试一次探测, probes=%d", probes)
	}
}

// ---------- loginVPNWithCreds ----------

func TestLoginVPNWithCredsSSOPriority(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{
		syncFunc: queueSync([]byte("JSESSIONID=pre"), []byte("JSESSIONID=post")),
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			return jwxtLoggedInBody(), nil
		},
	}
	_, adapter := newTestVPNService(stub, repo)

	got, err := adapter.LoginVPN(context.Background(), "vpnU", "account", "pass", "vpnU", "vpnP")
	if err != nil {
		t.Fatalf("loginVPNWithCreds err: %v", err)
	}
	if got["JSESSIONID"] != "post" {
		t.Errorf("SSO 优先应返回 post-auth 会话, got %v", got)
	}
	if stub.proxyCount != 1 {
		t.Errorf("SSO 成功不应触发表单登录, proxyCount=%d", stub.proxyCount)
	}
}

func TestLoginVPNWithCredsFormFallback(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{
		syncFunc: queueSync([]byte("JSESSIONID=pre"), []byte("JSESSIONID=post")),
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			if strings.Contains(url, "/cas/login") {
				return []byte(`<html><title>登录</title></html>`), nil // SSO 失败
			}
			return jwxtLoggedInBody(), nil // 表单登录成功
		},
	}
	_, adapter := newTestVPNService(stub, repo)

	got, err := adapter.LoginVPN(context.Background(), "vpnU", "account", "pass", "vpnU", "vpnP")
	if err != nil {
		t.Fatalf("loginVPNWithCreds err: %v", err)
	}
	if got["JSESSIONID"] != "post" {
		t.Errorf("表单回退应返回 post-auth 会话, got %v", got)
	}
	if stub.proxyCount != 2 {
		t.Errorf("SSO 失败应回退表单登录, proxyCount=%d", stub.proxyCount)
	}
}

func TestLoginVPNWithCredsNoPasswordNoFormFallback(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			return []byte(`<html><title>登录</title></html>`), nil // SSO 失败
		},
	}
	_, adapter := newTestVPNService(stub, repo)

	got, err := adapter.LoginVPN(context.Background(), "vpnU", "account", "", "vpnU", "vpnP")
	if err == nil {
		t.Fatal("password 为空且 SSO 失败应直接报错")
	}
	if got != nil {
		t.Errorf("失败不应返回 cookies, got %v", got)
	}
	if appErrCode(err) != apperror.ErrCodeUpstreamError {
		t.Errorf("应返回 ErrCodeUpstreamError, got %v", appErrCode(err))
	}
	if stub.proxyCount != 1 {
		t.Errorf("password 为空不应回退表单, proxyCount=%d", stub.proxyCount)
	}
}

// ---------- loginViaForm ----------

func TestLoginViaFormLoginFailed(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			return []byte(`<html><title>登录</title><form><input name="userAccount"></form></html>`), nil
		},
	}
	_, adapter := newTestVPNService(stub, repo)

	if _, err := adapter.loginViaForm(context.Background(), "vpnU", "account", "pass", "vpnU", "vpnP", validVPNCookies()); err == nil {
		t.Fatal("登录页响应应返回 ErrCodeLoginFailed")
	}
}

func TestLoginViaFormVPNLoginPageRetry(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	var stub *flowGatewayStub
	stub = &flowGatewayStub{
		loginFunc: func(ctx context.Context, account, password string) (map[string]string, error) {
			return validVPNCookies(), nil
		},
		syncFunc: queueSync([]byte("JSESSIONID=pre"), []byte("JSESSIONID=post")),
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			if stub.proxyCount == 1 {
				return vpnLoginPageBody(), nil // VPN 会话失效
			}
			return jwxtLoggedInBody(), nil // 重登后登录成功
		},
	}
	_, adapter := newTestVPNService(stub, repo)

	got, err := adapter.loginViaForm(context.Background(), "vpnU", "account", "pass", "vpnU", "vpnP", validVPNCookies())
	if err != nil {
		t.Fatalf("loginViaForm err: %v", err)
	}
	if got["JSESSIONID"] != "post" {
		t.Errorf("VPN 登录页应强制重登后重试, got %v", got)
	}
	if stub.loginCount != 1 {
		t.Errorf("VPN 登录页应触发重登, loginCount=%d", stub.loginCount)
	}
	if stub.proxyCount != 2 {
		t.Errorf("应重试一次登录 POST, proxyCount=%d", stub.proxyCount)
	}
}

// ---------- Proxy 重试编排（jwxt 会话过期触发 SSO 重登）----------

func TestProxyJwxtExpiredSSORelogin(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	var stub *flowGatewayStub
	stub = &flowGatewayStub{
		syncFunc: queueSync([]byte("JSESSIONID=pre"), []byte("JSESSIONID=new")),
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			if strings.Contains(url, "/cas/login") {
				return jwxtLoggedInBody(), nil // SSO 重登成功
			}
			if stub.proxyCount == 1 {
				return []byte(`<html><title>登录</title></html>`), nil // jwxt 会话过期
			}
			return []byte("ok"), nil
		},
	}
	svc, adapter := newTestVPNService(stub, repo)

	body, err := svc.Proxy(context.Background(), vpncasApp.VpnProxyRequest{
		UserID: "vpnU", VpnUser: "vpnU", VpnPass: "vpnP", Method: "GET", URL: "https://vpncas.example/http/xx/a.do",
		IsExpired: jwxtDomain.IsJwxtSessionExpired,
		ReLogin: func(ctx context.Context) (map[string]string, error) {
			return adapter.LoginVPN(ctx, "vpnU", "account", "pass", "vpnU", "vpnP")
		},
	})
	if err != nil {
		t.Fatalf("Proxy err: %v", err)
	}
	if string(body) != "ok" {
		t.Errorf("jwxt 会话过期应 SSO 重登后重试, got %q", body)
	}
	if stub.proxyCount != 3 {
		t.Errorf("应 casURL 触发 + 业务请求重试, proxyCount=%d", stub.proxyCount)
	}
}

// ---------- LoginJwxtApp / JwxtAppRequest ----------

const testJwxtAppTokenHTML = `<script>window.location.href='//jwxtapp.ahut.edu.cn/sjd/#/casLogin?token=JWT-TOKEN&userType=2'</script>`

func TestLoginJwxtAppSuccess(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
		return []byte(testJwxtAppTokenHTML), nil
	}}
	svc, _ := newTestVPNService(stub, repo)
	appAdapter := NewJwxtAppAdapter(svc)

	token, err := appAdapter.LoginJwxtApp(context.Background(), "vpnU", "vpnU", "vpnP")
	if err != nil {
		t.Fatalf("LoginJwxtApp err: %v", err)
	}
	if token != "JWT-TOKEN" {
		t.Errorf("token = %q, want JWT-TOKEN", token)
	}
}

func TestLoginJwxtAppRetryAfterReLogin(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	var stub *flowGatewayStub
	stub = &flowGatewayStub{
		loginFunc: func(ctx context.Context, account, password string) (map[string]string, error) {
			return validVPNCookies(), nil
		},
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			if stub.proxyCount == 1 {
				return []byte(`<html><title>Login - 安徽工业大学</title></html>`), nil // 旧 ticket 失效
			}
			return []byte(testJwxtAppTokenHTML), nil
		},
	}
	svc, _ := newTestVPNService(stub, repo)
	appAdapter := NewJwxtAppAdapter(svc)

	token, err := appAdapter.LoginJwxtApp(context.Background(), "vpnU", "vpnU", "vpnP")
	if err != nil {
		t.Fatalf("LoginJwxtApp err: %v", err)
	}
	if token != "JWT-TOKEN" {
		t.Errorf("重登后应返回 token, got %q", token)
	}
	if stub.loginCount < 1 {
		t.Errorf("应至少触发 1 次重登, loginCount=%d", stub.loginCount)
	}
}

func TestLoginJwxtAppRetryFails(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{
		loginFunc: func(ctx context.Context, account, password string) (map[string]string, error) {
			return validVPNCookies(), nil
		},
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			return []byte(`<html><title>Login - 安徽工业大学</title></html>`), nil
		},
	}
	svc, _ := newTestVPNService(stub, repo)
	appAdapter := NewJwxtAppAdapter(svc)

	if _, err := appAdapter.LoginJwxtApp(context.Background(), "vpnU", "vpnU", "vpnP"); err == nil {
		t.Fatal("重试后仍无 token 应返回错误")
	}
}

func TestJwxtAppRequest(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
		return []byte(`{"code":"1","Msg":"success"}`), nil
	}}
	svc, _ := newTestVPNService(stub, repo)
	appAdapter := NewJwxtAppAdapter(svc)

	body, err := appAdapter.JwxtAppRequest(context.Background(), "vpnU", "vpnU", "vpnP", "/student/termGPA", nil, "JWT-TOKEN")
	if err != nil {
		t.Fatalf("JwxtAppRequest err: %v", err)
	}
	if string(body) != `{"code":"1","Msg":"success"}` {
		t.Errorf("body = %q", body)
	}
	if stub.proxyCount != 1 {
		t.Errorf("正常响应不应触发重登, proxyCount=%d", stub.proxyCount)
	}
}

func TestJwxtAppRequestUnauthorizedRetry(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	var stub *flowGatewayStub
	stub = &flowGatewayStub{
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			if strings.Contains(url, "/cas/login") {
				return []byte(testJwxtAppTokenHTML), nil // 重登换新 token
			}
			if stub.proxyCount == 1 {
				return []byte(`{"code":"401","Msg":"非法访问"}`), nil
			}
			return []byte(`{"code":"1","Msg":"success"}`), nil
		},
	}
	svc, _ := newTestVPNService(stub, repo)
	appAdapter := NewJwxtAppAdapter(svc)

	body, err := appAdapter.JwxtAppRequest(context.Background(), "vpnU", "vpnU", "vpnP", "/student/termGPA", nil, "stale-token")
	if err != nil {
		t.Fatalf("JwxtAppRequest err: %v", err)
	}
	if string(body) != `{"code":"1","Msg":"success"}` {
		t.Errorf("401 应重登后重试, body = %q", body)
	}
	if stub.proxyCount != 3 {
		t.Errorf("应业务请求 + SSO + 业务请求共 3 次, proxyCount=%d", stub.proxyCount)
	}
}
