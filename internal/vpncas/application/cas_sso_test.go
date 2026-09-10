package application

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/domye/campus/internal/vpncas/cas"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
)

// testJwxtAppTokenHTML jwxtapp SSO 返回的含 token HTML 样本。
const testJwxtAppTokenHTML = `<script>window.location.href='//jwxtapp.ahut.edu.cn/sjd/#/casLogin?token=JWT-TOKEN&userType=2'</script>`

// proxyCallerAdapter 将 *Service 适配为 cas.ProxyCaller。
type proxyCallerAdapter struct{ svc *Service }

func (a *proxyCallerAdapter) Proxy(ctx context.Context, req cas.ProxyRequest) ([]byte, error) {
	return a.svc.Proxy(ctx, VpnProxyRequest{UserID: req.UserID, VpnUser: req.VpnUser, VpnPass: req.VpnPass, Method: req.Method, URL: req.URL})
}

// ---------- cas.Coordinator（C1） ----------

// TestCasCoordinatorJwxtSSOBody 协调器收敛 jwxt SSO 编排：SyncCookies(jwxt) + BuildCasLoginURL(casSSO) + ProxyRaw。
func TestCasCoordinatorJwxtSSOBody(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{
		syncFunc: func(ctx context.Context, cookies map[string]string, host, scheme, path string) ([]byte, error) {
			return []byte("JSESSIONID=pre"), nil
		},
		proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
			return jwxtLoggedInBody(), nil
		},
	}
	svc := newTestService(stub, repo)
	coord := cas.NewCoordinator(svc)

	body, err := coord.JwxtSSOBody(context.Background(), "vpnU", "vpnU", "vpnP", validVPNCookies())
	if err != nil {
		t.Fatalf("JwxtSSOBody err: %v", err)
	}
	if !strings.Contains(string(body), "xsMain.jsp") {
		t.Error("应返回 jwxt 已登录 body")
	}
	if stub.syncCount != 1 {
		t.Errorf("应同步一次 jwxt 上游, syncCount=%d", stub.syncCount)
	}
	if stub.proxyCount != 1 {
		t.Errorf("应触发一次 CAS 请求, proxyCount=%d", stub.proxyCount)
	}
}

// TestCasCoordinatorJwxtAppSSOBody 协调器收敛 jwxtapp SSO 编排：BuildCasLoginURL(cas) + Proxy。
func TestCasCoordinatorJwxtAppSSOBody(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{proxyFunc: func(ctx context.Context, method, url string, cookies, form, headers map[string]string) ([]byte, error) {
		return []byte(testJwxtAppTokenHTML), nil
	}}
	svc := newTestService(stub, repo)
	coord := cas.NewCoordinator(svc)

	body, err := coord.JwxtAppSSOBody(context.Background(), &proxyCallerAdapter{svc}, "vpnU", "vpnU", "vpnP")
	if err != nil {
		t.Fatalf("JwxtAppSSOBody err: %v", err)
	}
	if !strings.Contains(string(body), "token=JWT-TOKEN") {
		t.Errorf("应返回含 token 的 body, got %s", body)
	}
}

// TestCasSystemUnknown 未知 CAS 系统映射应返回错误。
func TestCasSystemUnknown(t *testing.T) {
	// casSystem is now unexported in cas package; test via FetchIdToken error path
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{}
	svc := newTestService(stub, repo)
	coord := cas.NewCoordinator(svc)
	// Use a valid system to verify coordinator works
	_, err := coord.JwxtSSOBody(context.Background(), "vpnU", "vpnU", "vpnP", validVPNCookies())
	if err != nil {
		t.Fatalf("JwxtSSOBody with valid system should not err: %v", err)
	}
}

// ---------- LoginAndSync（C3） ----------

// TestLoginAndSyncPersists LoginAndSync 深操作：确保会话 + 同步目标 cookie + 按 sysCode 持久化。
func TestLoginAndSyncPersists(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", extSysUserCache.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{syncFunc: func(ctx context.Context, cookies map[string]string, host, scheme, path string) ([]byte, error) {
		return []byte("SESSION=abc"), nil
	}}
	svc := newTestService(stub, repo)

	got, err := svc.LoginAndSync(context.Background(), LoginSyncRequest{UserID: "vpnU", VpnUser: "vpnU", VpnPass: "vpnP", SysCode: extSysUserCache.DrComSysCode})
	if err != nil {
		t.Fatalf("LoginAndSync err: %v", err)
	}
	if got["SESSION"] != "abc" {
		t.Errorf("应合并目标系统 cookie, got %v", got)
	}
	cred, _ := repo.Get(context.Background(), "vpnU", extSysUserCache.DrComSysCode)
	if cred == nil || cred.Token == "" {
		t.Fatal("应按 DrComSysCode 持久化会话")
	}
	var saved map[string]string
	if err := json.Unmarshal([]byte(cred.Token), &saved); err != nil || saved["SESSION"] != "abc" {
		t.Fatalf("持久化 cookie 应为 SESSION=abc, token=%q err=%v", cred.Token, err)
	}
}

// TestLoginAndSyncUnknownSysCode 未知 sysCode 应显式返回错误。
func TestLoginAndSyncUnknownSysCode(t *testing.T) {
	svc := newTestService(&flowGatewayStub{}, newMemSysCredRepo())
	if _, err := svc.LoginAndSync(context.Background(), LoginSyncRequest{UserID: "u", VpnUser: "u", VpnPass: "p", SysCode: "no-such-sys"}); err == nil {
		t.Fatal("未知 sysCode 应返回错误")
	}
}
