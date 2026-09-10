package application

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
)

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
