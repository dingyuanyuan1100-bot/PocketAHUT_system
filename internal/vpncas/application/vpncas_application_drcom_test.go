package application

import (
	"context"
	"encoding/base64"
	"errors"
	"testing"
	"time"

	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/vpncas/cas"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
)

// buildDrComTicket 构造含 idToken 的 CAS ticket（JWT 三段式）。
func buildDrComTicket(idToken string) string {
	payload := `{"idToken":"` + idToken + `"}`
	encoded := base64.RawURLEncoding.EncodeToString([]byte(payload))
	return "h." + encoded + ".sig"
}

// ---------- fetchIdToken ----------

func TestFetchIdTokenSuccess(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", credential.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	ticket := buildDrComTicket("idtok-1")
	stub := &flowGatewayStub{locationFunc: func(ctx context.Context, cookies map[string]string, url string) (string, error) {
		return "https://superapp.paas.ahut.edu.cn/page/index/index?ticket=" + ticket, nil
	}}
	svc := newTestService(stub, repo)
	coord := cas.NewCoordinator(svc)

	got, err := coord.FetchIDToken(context.Background(), nil, "vpnU", "vpnU", "vpnP", validVPNCookies())
	if err != nil {
		t.Fatalf("fetchIdToken err: %v", err)
	}
	if got != "idtok-1" {
		t.Errorf("idToken = %q, want idtok-1", got)
	}
}

func TestFetchIdTokenMissingTicket(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", credential.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{locationFunc: func(ctx context.Context, cookies map[string]string, url string) (string, error) {
		return "https://superapp.paas.ahut.edu.cn/page/index/index", nil
	}}
	svc := newTestService(stub, repo)
	coord := cas.NewCoordinator(svc)

	if _, err := coord.FetchIDToken(context.Background(), nil, "vpnU", "vpnU", "vpnP", validVPNCookies()); err == nil {
		t.Fatal("无 ticket 应返回错误")
	}
}

func TestFetchIdTokenGetLocationError(t *testing.T) {
	repo := newMemSysCredRepo()
	repo.inject("vpnU", credential.VpnCasSysCode, &extSysUserCache.SysCredential{
		Token:     testVPNSessionCookie,
		UpdatedAt: time.Now().Unix(),
	})
	stub := &flowGatewayStub{locationFunc: func(ctx context.Context, cookies map[string]string, url string) (string, error) {
		return "", errors.New("upstream down")
	}}
	svc := newTestService(stub, repo)
	coord := cas.NewCoordinator(svc)

	if _, err := coord.FetchIDToken(context.Background(), nil, "vpnU", "vpnU", "vpnP", validVPNCookies()); err == nil {
		t.Fatal("GetLocation 失败应向上返回错误")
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
				repo.inject("vpnU", credential.DrComSysCode, tt.cred)
			}
			svc := newTestService(&flowGatewayStub{}, repo)
			cookies, err := svc.loadCookiesWithCode(context.Background(), "vpnU", credential.DrComSysCode, "Dr.COM")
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
