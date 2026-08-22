package application

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
)

// buildDrComTicket 构造含 idToken 的 CAS ticket（JWT 三段式）。
func buildDrComTicket(idToken string) string {
	payload := `{"idToken":"` + idToken + `"}`
	encoded := base64.RawURLEncoding.EncodeToString([]byte(payload))
	return "h." + encoded + ".sig"
}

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

// ---------- fetchIdToken ----------

func TestFetchIdTokenSuccess(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	ticket := buildDrComTicket("idtok-1")
	stub := &flowGatewayStub{locationFunc: func(ctx context.Context, cookies map[string]string, url string) (string, error) {
		return "https://superapp.paas.ahut.edu.cn/page/index/index?ticket=" + ticket, nil
	}}
	svc, _ := newTestService(stub, repo)
	drcomAdapter := NewDrComAdapter(svc, &VpnTransportAdapter{Client: stub})

	got, err := drcomAdapter.fetchIdToken(context.Background(), "vpnU", "vpnP", validVPNCookies())
	if err != nil {
		t.Fatalf("fetchIdToken err: %v", err)
	}
	if got != "idtok-1" {
		t.Errorf("idToken = %q, want idtok-1", got)
	}
}

func TestFetchIdTokenMissingTicket(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{locationFunc: func(ctx context.Context, cookies map[string]string, url string) (string, error) {
		return "https://superapp.paas.ahut.edu.cn/page/index/index", nil
	}}
	svc, _ := newTestService(stub, repo)
	drcomAdapter := NewDrComAdapter(svc, &VpnTransportAdapter{Client: stub})

	if _, err := drcomAdapter.fetchIdToken(context.Background(), "vpnU", "vpnP", validVPNCookies()); err == nil {
		t.Fatal("无 ticket 应返回错误")
	}
}

func TestFetchIdTokenGetLocationError(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{locationFunc: func(ctx context.Context, cookies map[string]string, url string) (string, error) {
		return "", errors.New("upstream down")
	}}
	svc, _ := newTestService(stub, repo)
	drcomAdapter := NewDrComAdapter(svc, &VpnTransportAdapter{Client: stub})

	if _, err := drcomAdapter.fetchIdToken(context.Background(), "vpnU", "vpnP", validVPNCookies()); err == nil {
		t.Fatal("GetLocation 失败应向上返回错误")
	}
}

// ---------- LoginDrCom ----------

func TestLoginDrComSuccess(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	ticket := buildDrComTicket("idtok-1")
	stub := &flowGatewayStub{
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
	svc, _ := newTestService(stub, repo)
	drcomAdapter := NewDrComAdapter(svc, &VpnTransportAdapter{Client: stub})

	got, err := drcomAdapter.LoginDrCom(context.Background(), "vpnU", "vpnP")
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
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	ticket := buildDrComTicket("idtok-2")
	var locCalls int
	stub := &flowGatewayStub{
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
	svc, _ := newTestService(stub, repo)
	drcomAdapter := NewDrComAdapter(svc, &VpnTransportAdapter{Client: stub})

	if _, err := drcomAdapter.LoginDrCom(context.Background(), "vpnU", "vpnP"); err != nil {
		t.Fatalf("LoginDrCom err: %v", err)
	}
	if stub.loginCount != 1 {
		t.Errorf("ticket 失败应强制重登, loginCount=%d", stub.loginCount)
	}
}

func TestLoginDrComVTokenLoginFailed(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	ticket := buildDrComTicket("idtok-1")
	stub := &flowGatewayStub{
		locationFunc: func(ctx context.Context, cookies map[string]string, url string) (string, error) {
			return "https://superapp.paas.ahut.edu.cn/page/index/index?ticket=" + ticket, nil
		},
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			return []byte(`<html>欢迎登录用户自助服务系统</html>`), nil // 未登录成功
		},
	}
	svc, _ := newTestService(stub, repo)
	drcomAdapter := NewDrComAdapter(svc, &VpnTransportAdapter{Client: stub})

	if _, err := drcomAdapter.LoginDrCom(context.Background(), "vpnU", "vpnP"); err == nil {
		t.Fatal("vTokenLogin 未建立会话应返回错误")
	}
}

// ---------- DrComRequest ----------

func TestDrComRequestSuccess(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	repo.inject("vpnU", extSysUserCache.DrComSysCode, &extSysUserCache.SysCredential{
		Token:     `{"SESSION":"abc"}`,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
		return []byte(`{"ok":1}`), nil
	}}
	svc, _ := newTestService(stub, repo)
	drcomAdapter := NewDrComAdapter(svc, &VpnTransportAdapter{Client: stub})

	body, err := drcomAdapter.DrComRequest(context.Background(), "vpnU", "vpnP", "GET", "/Self/api/info", nil)
	if err != nil {
		t.Fatalf("DrComRequest err: %v", err)
	}
	if string(body) != `{"ok":1}` {
		t.Errorf("body = %q", body)
	}
}

func TestDrComRequestSessionExpiredRelogin(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	ticket := buildDrComTicket("idtok-1")
	var stub *flowGatewayStub
	firstBizReq := true
	stub = &flowGatewayStub{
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
	svc, _ := newTestService(stub, repo)
	drcomAdapter := NewDrComAdapter(svc, &VpnTransportAdapter{Client: stub})

	body, err := drcomAdapter.DrComRequest(context.Background(), "vpnU", "vpnP", "GET", "/Self/api/info", nil)
	if err != nil {
		t.Fatalf("DrComRequest err: %v", err)
	}
	if string(body) != `{"ok":1}` {
		t.Errorf("会话过期应重登后重试, body = %q", body)
	}
}

// ---------- loadCookiesWithCode（Dr.COM 凭证） ----------

func TestLoadDrComCookies(t *testing.T) {
	valid := &extSysUserCache.SysCredential{Token: `{"SESSION":"abc"}`, UpdatedAt: time.Now().Unix()}
	expired := &extSysUserCache.SysCredential{Token: `{"SESSION":"abc"}`, UpdatedAt: time.Now().Unix() - int64(sessionTTL.Seconds()) - 1}

	tests := []struct {
		name    string
		cred    *extSysUserCache.SysCredential
		wantErr bool
	}{
		{name: "有效", cred: valid, wantErr: false},
		{name: "无凭证", cred: nil, wantErr: true},
		{name: "TTL 过期", cred: expired, wantErr: true},
		{name: "解析失败", cred: &extSysUserCache.SysCredential{Token: "not-json", UpdatedAt: time.Now().Unix()}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMemSysCredRepo()
			if tt.cred != nil {
				repo.inject("vpnU", extSysUserCache.DrComSysCode, tt.cred)
			}
			svc, _ := newTestService(&flowGatewayStub{}, repo)
			cookies, err := svc.loadCookiesWithCode(context.Background(), "vpnU", extSysUserCache.DrComSysCode, "Dr.COM")
			if tt.wantErr {
				if err == nil {
					t.Fatal("应返回错误")
				}
				return
			}
			if err != nil {
				t.Fatalf("loadCookiesWithCode err: %v", err)
			}
			if cookies["SESSION"] != "abc" {
				t.Errorf("cookies = %v", cookies)
			}
		})
	}
}
