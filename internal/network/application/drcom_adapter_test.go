package application

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/domye/campus/internal/client"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
)

// ---------- 测试替身 ----------

// drcomGatewayStub 可编程 VPN 网关替身，记录登录调用次数。
type drcomGatewayStub struct {
	loginFunc    func(ctx context.Context, account, password string) (map[string]string, error)
	proxyFunc    func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error)
	syncFunc     func(ctx context.Context, cookies map[string]string, host, scheme, path string) ([]byte, error)
	locationFunc func(ctx context.Context, cookies map[string]string, url string) (string, error)
	loginCount   int
}

func (g *drcomGatewayStub) LoginFlow(ctx context.Context, account, password string) (map[string]string, error) {
	g.loginCount++
	if g.loginFunc != nil {
		return g.loginFunc(ctx, account, password)
	}
	return nil, nil
}

func (g *drcomGatewayStub) CookieSyncRequest(ctx context.Context, cookies map[string]string, host, scheme, path string) ([]byte, error) {
	if g.syncFunc != nil {
		return g.syncFunc(ctx, cookies, host, scheme, path)
	}
	return nil, nil
}

func (g *drcomGatewayStub) ProxyRequest(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
	if g.proxyFunc != nil {
		return g.proxyFunc(ctx, method, url, cookies, form, headers)
	}
	return nil, nil
}

func (g *drcomGatewayStub) TriggerSession(context.Context, map[string]string, string, string) {}

func (g *drcomGatewayStub) GetLocation(ctx context.Context, cookies map[string]string, url string) (string, error) {
	if g.locationFunc != nil {
		return g.locationFunc(ctx, cookies, url)
	}
	return "", nil
}

var _ client.VpnCasGateway = (*drcomGatewayStub)(nil)

// memDrComRepo 内存凭证仓库，模拟 SysCredentialRepo 的 Token/UpdatedAt 语义。
type memDrComRepo struct {
	store map[string]*extSysUserCache.SysCredential
}

func newMemDrComRepo() *memDrComRepo {
	return &memDrComRepo{store: make(map[string]*extSysUserCache.SysCredential)}
}

func (m *memDrComRepo) key(userID, sysCode string) string { return userID + "|" + sysCode }

func (m *memDrComRepo) Get(_ context.Context, userID, sysCode string) (*extSysUserCache.SysCredential, error) {
	c, ok := m.store[m.key(userID, sysCode)]
	if !ok {
		return nil, nil
	}
	cp := *c
	return &cp, nil
}

func (m *memDrComRepo) All(_ context.Context, userID string) (extSysUserCache.SysCredentials, error) {
	out := make(extSysUserCache.SysCredentials)
	for k, v := range m.store {
		if rest, ok := strings.CutPrefix(k, userID+"|"); ok {
			out[rest] = v
		}
	}
	return out, nil
}

func (m *memDrComRepo) Set(_ context.Context, userID, sysCode, token string) error {
	c, ok := m.store[m.key(userID, sysCode)]
	if !ok {
		c = &extSysUserCache.SysCredential{}
		m.store[m.key(userID, sysCode)] = c
	}
	c.Token = token
	c.UpdatedAt = time.Now().Unix()
	return nil
}

func (m *memDrComRepo) Delete(_ context.Context, userID, sysCode string) error {
	delete(m.store, m.key(userID, sysCode))
	return nil
}

func (m *memDrComRepo) GetElectricityCredential(context.Context) (map[string]string, error) { return nil, nil }

func (m *memDrComRepo) SetElectricityCredential(context.Context, map[string]string) error { return nil }

func (m *memDrComRepo) inject(userID, sysCode string, c *extSysUserCache.SysCredential) {
	m.store[m.key(userID, sysCode)] = c
}

var _ extSysUserCache.SysCredentialRepoInterface = (*memDrComRepo)(nil)

// newDrComService 用真实构造器组装 VPN core，并挂上 Dr.Com 适配器。
func newDrComService(stub client.VpnCasGateway, repo extSysUserCache.SysCredentialRepoInterface) (*vpncasApp.Service, *DrComAdapter) {
	svc := vpncasApp.NewService(stub, nil, nil, repo)
	return svc, NewDrComAdapter(svc)
}

const (
	testVpnCookieKey     = "wengine_vpn_ticket_test"
	testVPNSessionCookie = `{"wengine_vpn_ticket_test":"ticket-abc"}`
)

func validVPNCookies() map[string]string {
	return map[string]string{testVpnCookieKey: "ticket-abc"}
}

// buildDrComTicket 构造含 idToken 的 CAS ticket（JWT 三段式）。
func buildDrComTicket(idToken string) string {
	payload := `{"idToken":"` + idToken + `"}`
	encoded := base64.RawURLEncoding.EncodeToString([]byte(payload))
	return "h." + encoded + ".sig"
}

// ---------- isDrComLoggedIn / isDrComLoginPage ----------

func TestIsDrComLoggedIn(t *testing.T) {
	tests := []struct {
		name string
		body string
		want bool
	}{
		{name: "已用时长", body: `<html>已用时长 100h</html>`, want: true},
		{name: "账户余额", body: `<html>账户余额 ￥10</html>`, want: true},
		{name: "userName", body: `<html><span>userName: xxx</span></html>`, want: true},
		{name: "登录页", body: `<html>欢迎登录用户自助服务系统</html>`, want: false},
		{name: "空响应", body: ``, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isDrComLoggedIn([]byte(tt.body)); got != tt.want {
				t.Errorf("isDrComLoggedIn(%q) = %v, want %v", tt.body, got, tt.want)
			}
		})
	}
}

func TestIsDrComLoginPage(t *testing.T) {
	tests := []struct {
		name string
		body string
		want bool
	}{
		{name: "欢迎登录", body: `<html>欢迎登录用户自助服务系统</html>`, want: true},
		{name: "login/verify", body: `<html>请前往 login/verify</html>`, want: true},
		{name: "请输入账号", body: `<html>请输入账号</html>`, want: true},
		{name: "已登录页", body: `<html>账户余额 ￥10</html>`, want: false},
		{name: "空响应", body: ``, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isDrComLoginPage([]byte(tt.body)); got != tt.want {
				t.Errorf("isDrComLoginPage(%q) = %v, want %v", tt.body, got, tt.want)
			}
		})
	}
}

// ---------- LoginDrCom ----------

func TestLoginDrComSuccess(t *testing.T) {
	repo := newMemDrComRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	ticket := buildDrComTicket("idtok-1")
	stub := &drcomGatewayStub{
		locationFunc: func(ctx context.Context, cookies map[string]string, url string) (string, error) {
			return "https://superapp.paas.ahut.edu.cn/page/index/index?ticket=" + ticket, nil
		},
		syncFunc: func(ctx context.Context, cookies map[string]string, host, scheme, path string) ([]byte, error) {
			return []byte("SESSION=abc; SERVERID=pc"), nil
		},
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			return []byte(`<html>账户余额 ￥10</html>`), nil
		},
	}
	_, drcomAdapter := newDrComService(stub, repo)

	got, err := drcomAdapter.LoginDrCom(context.Background(), "vpnU", "vpnU", "vpnP")
	if err != nil {
		t.Fatalf("LoginDrCom err: %v", err)
	}
	if got["SESSION"] != "abc" {
		t.Errorf("应合并 Dr.COM 会话 cookie, got %v", got)
	}
	cred, _ := repo.Get(context.Background(), "vpnU", extSysUserCache.DrComSysCode)
	if cred == nil {
		t.Fatal("应持久化 Dr.COM 会话")
	}
	var saved map[string]string
	if err := json.Unmarshal([]byte(cred.Token), &saved); err != nil || saved["SESSION"] != "abc" {
		t.Fatalf("应持久化 Dr.COM 会话 cookie, cred=%v err=%v", cred, err)
	}
}

func TestLoginDrComReloginOnIdTokenFailure(t *testing.T) {
	repo := newMemDrComRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	ticket := buildDrComTicket("idtok-2")
	var locCalls int
	stub := &drcomGatewayStub{
		loginFunc: func(ctx context.Context, account, password string) (map[string]string, error) {
			return validVPNCookies(), nil
		},
		locationFunc: func(ctx context.Context, cookies map[string]string, url string) (string, error) {
			locCalls++
			if locCalls == 1 {
				return "https://superapp.paas.ahut.edu.cn/page/index/index", nil // 无 ticket → 失败
			}
			return "https://superapp.paas.ahut.edu.cn/page/index/index?ticket=" + ticket, nil
		},
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			return []byte(`<html>账户余额 ￥10</html>`), nil
		},
	}
	_, drcomAdapter := newDrComService(stub, repo)

	if _, err := drcomAdapter.LoginDrCom(context.Background(), "vpnU", "vpnU", "vpnP"); err != nil {
		t.Fatalf("LoginDrCom err: %v", err)
	}
	if stub.loginCount != 1 {
		t.Errorf("ticket 失败应强制重登, loginCount=%d", stub.loginCount)
	}
}

func TestLoginDrComVTokenLoginFailed(t *testing.T) {
	repo := newMemDrComRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	ticket := buildDrComTicket("idtok-1")
	stub := &drcomGatewayStub{
		locationFunc: func(ctx context.Context, cookies map[string]string, url string) (string, error) {
			return "https://superapp.paas.ahut.edu.cn/page/index/index?ticket=" + ticket, nil
		},
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			return []byte(`<html>欢迎登录用户自助服务系统</html>`), nil // 未登录成功
		},
	}
	_, drcomAdapter := newDrComService(stub, repo)

	if _, err := drcomAdapter.LoginDrCom(context.Background(), "vpnU", "vpnU", "vpnP"); err == nil {
		t.Fatal("vTokenLogin 未建立会话应返回错误")
	}
}

// ---------- DrComRequest ----------

func TestDrComRequestSuccess(t *testing.T) {
	repo := newMemDrComRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	repo.inject("vpnU", extSysUserCache.DrComSysCode, &extSysUserCache.SysCredential{
		Token:     `{"SESSION":"abc"}`,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &drcomGatewayStub{proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
		return []byte(`{"ok":1}`), nil
	}}
	_, drcomAdapter := newDrComService(stub, repo)

	body, err := drcomAdapter.DrComRequest(context.Background(), "vpnU", "vpnU", "vpnP", "GET", "/Self/api/info", nil)
	if err != nil {
		t.Fatalf("DrComRequest err: %v", err)
	}
	if string(body) != `{"ok":1}` {
		t.Errorf("body = %q", body)
	}
}

func TestDrComRequestSessionExpiredRelogin(t *testing.T) {
	repo := newMemDrComRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	ticket := buildDrComTicket("idtok-1")
	firstBizReq := true
	stub := &drcomGatewayStub{
		locationFunc: func(ctx context.Context, cookies map[string]string, url string) (string, error) {
			return "https://superapp.paas.ahut.edu.cn/page/index/index?ticket=" + ticket, nil
		},
		syncFunc: func(ctx context.Context, cookies map[string]string, host, scheme, path string) ([]byte, error) {
			return []byte("SESSION=abc"), nil
		},
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			if strings.Contains(url, "/Self/login/vTokenLogin") {
				return []byte(`<html>账户余额 ￥10</html>`), nil
			}
			if firstBizReq {
				firstBizReq = false
				return []byte(`<html>欢迎登录用户自助服务系统</html>`), nil
			}
			return []byte(`{"ok":1}`), nil
		},
	}
	_, drcomAdapter := newDrComService(stub, repo)

	body, err := drcomAdapter.DrComRequest(context.Background(), "vpnU", "vpnU", "vpnP", "GET", "/Self/api/info", nil)
	if err != nil {
		t.Fatalf("DrComRequest err: %v", err)
	}
	if string(body) != `{"ok":1}` {
		t.Errorf("会话过期应重登后重试, body = %q", body)
	}
}
