package credential_test

import (
	"context"
	"errors"
	"testing"

	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/pkg/session"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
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

// countingRepo 记录按 userID 查询次数与最近一次 sysCode，用于断言「不做重复查询」与授权来源。
type countingRepo struct {
	byUserID *extSysUserDB.SysUser
	err      error
	queries  int
	lastCode string
}

func (m *countingRepo) GetSysUserByUserID(_ context.Context, _, sysCode string) (*extSysUserDB.SysUser, error) {
	m.queries++
	m.lastCode = sysCode
	return m.byUserID, m.err
}
func (m *countingRepo) GetSysUserByUsername(_ context.Context, _, _ string) (*extSysUserDB.SysUser, error) {
	return nil, nil
}
func (m *countingRepo) DeleteSysUser(_ context.Context, _, _ string) error { return nil }
func (m *countingRepo) ListSysUsersByUserID(_ context.Context, _ string) ([]extSysUserDB.SysUser, error) {
	return nil, nil
}
func (m *countingRepo) UpsertSysUser(_ context.Context, _, _, _, _ string) error { return nil }
func (m *countingRepo) UpdateVpnEnabled(_ context.Context, _, _ string, _ *bool) error {
	return nil
}

var _ extSysUserDB.ExtUserRepoInterface = (*countingRepo)(nil)

func newBoundSystem(repo extSysUserDB.ExtUserRepoInterface, login credential.LoginFunc) *credential.BoundSystem {
	return credential.NewBoundSystem(credential.BoundSystemOptions{
		Resolver:    credential.NewResolver(repo),
		Tokens:      &memTokenRepo{tokens: map[string]string{}},
		SysCode:     "sys",
		NotBoundMsg: "未绑定",
		Login:       login,
	})
}

// loginCounting 返回带调用计数的登录函数，并记录收到的绑定账密。
func loginCounting(calls *int, gotUser, gotPass *string) credential.LoginFunc {
	return func(_ context.Context, _, account, password string) (*session.CachedCredential, error) {
		*calls++
		*gotUser, *gotPass = account, password
		return &session.CachedCredential{Cookies: map[string]string{"tk": "new"}}, nil
	}
}

// 缓存命中但 DB 绑定已删除：必须报错，不得复用缓存（authority 不变量）。
func TestBoundSystem_CacheHitUnboundFails(t *testing.T) {
	tokens := &memTokenRepo{tokens: map[string]string{"sys:u1": `{"tk":"cached"}`}}
	repo := &mockRepo{err: errors.New("record not found")}
	calls := 0
	var u, p string
	sys := newBoundSystemWithTokens(repo, tokens, loginCounting(&calls, &u, &p))

	if _, err := sys.Ensure(context.Background(), "u1", false); err == nil {
		t.Fatal("expected error for unbound user with cached token")
	}
	if calls != 0 {
		t.Fatalf("login must not run after authority check failed, got %d calls", calls)
	}
}

// 缓存命中且绑定有效：复用缓存，不触发登录。
func TestBoundSystem_CacheHitReused(t *testing.T) {
	tokens := &memTokenRepo{tokens: map[string]string{"sys:u1": `{"tk":"cached"}`}}
	repo := &mockRepo{byUserID: &extSysUserDB.SysUser{Username: "u", Password: "x"}}
	calls := 0
	var u, p string
	sys := newBoundSystemWithTokens(repo, tokens, loginCounting(&calls, &u, &p))

	cookies, err := sys.EnsureCookies(context.Background(), "u1", false)
	if err != nil {
		t.Fatal(err)
	}
	if cookies["tk"] != "cached" || calls != 0 {
		t.Fatalf("got cookies %v, login calls %d", cookies, calls)
	}
}

// 缓存 miss：登录一次并回写缓存；登录收到的是本模块解析出的绑定账密。
func TestBoundSystem_CacheMissLogins(t *testing.T) {
	tokens := &memTokenRepo{tokens: map[string]string{}}
	repo := &mockRepo{byUserID: &extSysUserDB.SysUser{Username: "acct", Password: "pw"}}
	calls := 0
	var u, p string
	sys := newBoundSystemWithTokens(repo, tokens, loginCounting(&calls, &u, &p))

	cookies, err := sys.EnsureCookies(context.Background(), "u1", false)
	if err != nil {
		t.Fatal(err)
	}
	if cookies["tk"] != "new" || calls != 1 {
		t.Fatalf("got cookies %v, login calls %d", cookies, calls)
	}
	if u != "acct" || p != "pw" {
		t.Fatalf("login got (%q,%q), want (\"acct\",\"pw\")", u, p)
	}
	if _, ok := tokens.tokens["sys:u1"]; !ok {
		t.Fatal("token not persisted after login")
	}
}

// EnsureResolved 在缓存命中时复用调用方已校验的绑定行：不得再查一次库。
func TestBoundSystem_EnsureResolvedSkipsGuardQuery(t *testing.T) {
	repo := &countingRepo{byUserID: &extSysUserDB.SysUser{UserID: "u1", Username: "acct", Password: "pw"}}
	sys := newBoundSystem(repo, func(context.Context, string, string, string) (*session.CachedCredential, error) {
		return nil, errors.New("login must not run on cache hit")
	})
	if err := sys.SaveCookies(context.Background(), "u1", map[string]string{"tk": "cached"}); err != nil {
		t.Fatal(err)
	}

	cred, err := sys.EnsureResolved(context.Background(), &extSysUserDB.SysUser{UserID: "u1"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if cred.Cookies["tk"] != "cached" {
		t.Fatalf("got %v", cred.Cookies)
	}
	if repo.queries != 0 {
		t.Fatalf("EnsureResolved 不应重复查库，got %d queries", repo.queries)
	}
}

// AuthSysCode：缓存槽位与授权来源可分离，存在性校验与账密解析都用授权来源 sysCode。
func TestBoundSystem_AuthSysCodeDrivesAuthority(t *testing.T) {
	repo := &countingRepo{byUserID: &extSysUserDB.SysUser{Username: "acct", Password: "pw"}}
	calls := 0
	sys := credential.NewBoundSystem(credential.BoundSystemOptions{
		Resolver:    credential.NewResolver(repo),
		Tokens:      &memTokenRepo{tokens: map[string]string{}},
		SysCode:     "electricity",
		NotBoundMsg: "请先绑定智慧校园账号",
		AuthSysCode: "vpncas",
		Login: func(context.Context, string, string, string) (*session.CachedCredential, error) {
			calls++
			return &session.CachedCredential{Cookies: map[string]string{"EF.SessionId": "s"}}, nil
		},
	})

	if _, err := sys.EnsureCookies(context.Background(), "u1", false); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("login calls = %d", calls)
	}
	if repo.lastCode != "vpncas" {
		t.Fatalf("绑定解析 sysCode = %q, want vpncas", repo.lastCode)
	}
}

// newBoundSystemWithTokens 使用固定 token 仓储构造入口（缓存命中/未绑定用例需要预置 token）。
func newBoundSystemWithTokens(repo extSysUserDB.ExtUserRepoInterface, tokens *memTokenRepo, login credential.LoginFunc) *credential.BoundSystem {
	return credential.NewBoundSystem(credential.BoundSystemOptions{
		Resolver:    credential.NewResolver(repo),
		Tokens:      tokens,
		SysCode:     "sys",
		NotBoundMsg: "未绑定",
		Login:       login,
	})
}
