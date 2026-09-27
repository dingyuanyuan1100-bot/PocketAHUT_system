package credential_test

import (
	"context"
	"errors"
	"testing"

	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/session"
)

// memTokenRepo 内存 token 仓储。
type memTokenRepo struct{ tokens map[string]string }

func (m *memTokenRepo) Get(_ context.Context, key, sysCode string) (string, bool, error) {
	v, ok := m.tokens[sysCode+":"+key]
	return v, ok, nil
}
func (m *memTokenRepo) Set(_ context.Context, key, sysCode, token string) error {
	m.tokens[sysCode+":"+key] = token
	return nil
}

var _ session.TokenCredentialRepo = (*memTokenRepo)(nil)

func newBoundSystem(tokens *memTokenRepo, login credential.LoginFunc) *credential.BoundSystem {
	return credential.NewBoundSystem(credential.BoundSystemOptions{
		Tokens:      tokens,
		SysCode:     "sys",
		NotBoundMsg: "未绑定",
		Login:       login,
	})
}

// 无 context 凭证且无缓存：报未绑定。
func TestBoundSystem_NoContextNoCache(t *testing.T) {
	sys := newBoundSystem(&memTokenRepo{tokens: map[string]string{}}, nil)
	_, err := sys.EnsureCookies(context.Background(), "u1", false)
	if err == nil {
		t.Fatal("expected error for user with no credentials")
	}
}

// 有 context 凭证且无缓存：登录并回写缓存。
func TestBoundSystem_ContextCredentialLogins(t *testing.T) {
	tokens := &memTokenRepo{tokens: map[string]string{}}
	calls := 0
	sys := newBoundSystem(tokens, func(_ context.Context, _, account, password string) (*session.CachedCredential, error) {
		calls++
		if account != "acct" || password != "pw" {
			t.Fatalf("login got (%q,%q), want (\"acct\",\"pw\")", account, password)
		}
		return &session.CachedCredential{Cookies: map[string]string{"tk": "new"}}, nil
	})

	ctx := credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{
		"sys": {Account: "acct", Password: "pw"},
	})
	cookies, err := sys.EnsureCookies(ctx, "u1", false)
	if err != nil {
		t.Fatal(err)
	}
	if cookies["tk"] != "new" || calls != 1 {
		t.Fatalf("got cookies %v, login calls %d", cookies, calls)
	}
	if _, ok := tokens.tokens["sys:u1"]; !ok {
		t.Fatal("token not persisted after login")
	}
}

// 缓存命中 + context 有凭证：复用缓存，不触发登录。
func TestBoundSystem_CacheHitReused(t *testing.T) {
	tokens := &memTokenRepo{tokens: map[string]string{"sys:u1": `{"tk":"cached"}`}}
	calls := 0
	sys := newBoundSystem(tokens, func(_ context.Context, _, _, _ string) (*session.CachedCredential, error) {
		calls++
		return nil, nil
	})

	ctx := CredsCtx(credential.SystemCredsMap{"sys": {Account: "u",}})
	cookies, err := sys.EnsureCookies(ctx, "u1", false)
	if err != nil {
		t.Fatal(err)
	}
	if cookies["tk"] != "cached" || calls != 0 {
		t.Fatalf("got cookies %v, login calls %d", cookies, calls)
	}
}

// 缓存命中但无 context 凭证：复用缓存（解绑时由调用方清缓存）。
func TestBoundSystem_CacheHitNoCredsReused(t *testing.T) {
	tokens := &memTokenRepo{tokens: map[string]string{"sys:u1": `{"tk":"cached"}`}}
	calls := 0
	sys := newBoundSystem(tokens, func(_ context.Context, _, _, _ string) (*session.CachedCredential, error) {
		calls++
		return nil, nil
	})

	cookies, err := sys.EnsureCookies(context.Background(), "u1", false)
	if err != nil {
		t.Fatal(err)
	}
	if cookies["tk"] != "cached" || calls != 0 {
		t.Fatalf("got cookies %v, login calls %d", cookies, calls)
	}
}

// AuthSysCode 与 SysCode 不一致：只按 authSysCode 查找，不回退 sysCode。
func TestBoundSystem_AuthSysCodeDrivesAuthority(t *testing.T) {
	tokens := &memTokenRepo{tokens: map[string]string{}}
	calls := 0
	sys := credential.NewBoundSystem(credential.BoundSystemOptions{
		Tokens:      tokens,
		SysCode:     "electricity",
		NotBoundMsg: "请先绑定智慧校园账号",
		AuthSysCode: "vpncas",
		Login: func(_ context.Context, _, account, password string) (*session.CachedCredential, error) {
			calls++
			if account != "vpn_user" || password != "vpn_pass" {
				t.Fatalf("login got (%q,%q), want vpn creds", account, password)
			}
			return &session.CachedCredential{Cookies: map[string]string{"EF.SessionId": "s"}}, nil
		},
	})

	// context 中按 sysCode "vpncas" 存储（前端发送的 key）
	ctx := credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{
		"vpncas": {Account: "vpn_user", Password: "vpn_pass"},
	})
	if _, err := sys.EnsureCookies(ctx, "u1", false); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("login calls = %d", calls)
	}
}

// AuthSysCode 与 SysCode 不一致：凭证只按 sysCode 送达时不回退，直接 NOT_BOUND。
func TestBoundSystem_SysCodeOnlyReturnsNotBound(t *testing.T) {
	sys := credential.NewBoundSystem(credential.BoundSystemOptions{
		Tokens:      &memTokenRepo{tokens: map[string]string{}},
		SysCode:     "electricity",
		NotBoundMsg: "请先绑定智慧校园账号",
		AuthSysCode: "vpncas",
		Login: func(_ context.Context, _, _, _ string) (*session.CachedCredential, error) {
			t.Fatal("不应触发登录")
			return nil, nil
		},
	})

	// 前端只按业务子系统 key 发送，未发送授权来源凭证
	ctx := credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{
		"electricity": {Account: "biz_user", Password: "biz_pass"},
	})
	_, err := sys.EnsureCookies(ctx, "u1", false)
	if err == nil {
		t.Fatal("expected NOT_BOUND, got nil")
	}
	var appErr *apperror.AppError
	if !errors.As(err, &appErr) || appErr.Code != apperror.ErrCodeNotBound {
		t.Fatalf("expected NOT_BOUND, got %v", err)
	}
}

// 缓存 miss + 无 context 凭证 → NOT_BOUND。
func TestBoundSystem_NoCacheNoCredsReturnsNotBound(t *testing.T) {
	tokens := &memTokenRepo{tokens: map[string]string{}}
	calls := 0
	sys := credential.NewBoundSystem(credential.BoundSystemOptions{
		Tokens:      tokens,
		SysCode:     "electricity",
		NotBoundMsg: "请先绑定智慧校园账号",
		AuthSysCode: "vpncas",
		Login: func(_ context.Context, _, _, _ string) (*session.CachedCredential, error) {
			calls++
			t.Fatal("不应触发登录")
			return nil, nil
		},
	})

	_, err := sys.EnsureCookies(context.Background(), "u1", false)
	if err == nil {
		t.Fatal("expected error")
	}
	var appErr *apperror.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected AppError, got %T: %v", err, err)
	}
	if appErr.Code != apperror.ErrCodeNotBound {
		t.Errorf("expected NOT_BOUND, got %s", appErr.Code)
	}
	if calls != 0 {
		t.Errorf("不应触发登录, calls=%d", calls)
	}
}
