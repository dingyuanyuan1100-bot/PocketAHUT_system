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

func newBoundSystem(t *testing.T, repo *mockRepo, tokens *memTokenRepo, login credential.LoginFunc) *credential.BoundSystem {
	t.Helper()
	return credential.NewBoundSystem(credential.BoundSystemOptions{
		Resolver:    credential.NewResolver(repo),
		Tokens:      tokens,
		SysCode:     "sys",
		NotBoundMsg: "未绑定",
		Login:       login,
	})
}

func loginOnce(calls *int, count int) credential.LoginFunc {
	return func(_ context.Context, _ string) (*session.CachedCredential, error) {
		*calls++
		return &session.CachedCredential{Cookies: map[string]string{"tk": "new"}}, nil
	}
}

// 缓存命中但 DB 绑定已删除：必须报错，不得复用缓存（authority 不变量）。
func TestBoundSystem_CacheHitUnboundFails(t *testing.T) {
	tokens := &memTokenRepo{tokens: map[string]string{"sys:u1": `{"tk":"cached"}`}}
	repo := &mockRepo{err: errors.New("record not found")}
	calls := 0
	sys := newBoundSystem(t, repo, tokens, loginOnce(&calls, 0))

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
	sys := newBoundSystem(t, repo, tokens, loginOnce(&calls, 0))

	cookies, err := sys.EnsureCookies(context.Background(), "u1", false)
	if err != nil {
		t.Fatal(err)
	}
	if cookies["tk"] != "cached" || calls != 0 {
		t.Fatalf("got cookies %v, login calls %d", cookies, calls)
	}
}

// 缓存 miss：登录一次并回写缓存。
func TestBoundSystem_CacheMissLogins(t *testing.T) {
	tokens := &memTokenRepo{tokens: map[string]string{}}
	repo := &mockRepo{byUserID: &extSysUserDB.SysUser{Username: "u", Password: "x"}}
	calls := 0
	sys := newBoundSystem(t, repo, tokens, loginOnce(&calls, 0))

	cookies, err := sys.EnsureCookies(context.Background(), "u1", false)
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

// 调用方已持有绑定行：缓存命中时不得再查库（教务直连路径的热路径约束）。
func TestBoundSystem_EnsureForWithBindingSkipsQuery(t *testing.T) {
	tokens := &memTokenRepo{tokens: map[string]string{"sys:u1": `{"tk":"cached"}`}}
	binding := &extSysUserDB.SysUser{UserID: "u1", SysCode: "sys"}
	repo := &mockRepo{byUserID: binding}
	calls := 0
	sys := newBoundSystem(t, repo, tokens, loginOnce(&calls, 0))

	cred, err := sys.EnsureFor(context.Background(), "u1", credential.EnsureOptions{Binding: binding})
	if err != nil {
		t.Fatal(err)
	}
	if cred.Cookies["tk"] != "cached" || calls != 0 {
		t.Fatalf("got cookies %v, login calls %d", cred.Cookies, calls)
	}
	if repo.queries.Load() != 0 {
		t.Fatalf("binding 已提供时不应查库，实际查询 %d 次", repo.queries.Load())
	}
}

// Valid 判定缓存内容不可用时强制重登一次，而不是把坏凭证交给调用方。
func TestBoundSystem_EnsureForInvalidCacheRelogins(t *testing.T) {
	tokens := &memTokenRepo{tokens: map[string]string{"sys:u1": `{"tk":""}`}}
	repo := &mockRepo{byUserID: &extSysUserDB.SysUser{Username: "u", Password: "x"}}
	calls := 0
	sys := newBoundSystem(t, repo, tokens, loginOnce(&calls, 0))

	cred, err := sys.EnsureFor(context.Background(), "u1", credential.EnsureOptions{
		Valid: func(c *session.CachedCredential) bool { return c.Cookies["tk"] != "" },
	})
	if err != nil {
		t.Fatal(err)
	}
	if cred.Cookies["tk"] != "new" || calls != 1 {
		t.Fatalf("got cookies %v, login calls %d", cred.Cookies, calls)
	}
}

// Authorize 覆盖默认的 sysCode 绑定校验：授权来源为其他系统时，本系统绑定行不存在仍可复用缓存。
func TestBoundSystem_AuthorizeOverride(t *testing.T) {
	tokens := &memTokenRepo{tokens: map[string]string{"sys:u1": `{"tk":"cached"}`}}
	repo := &mockRepo{err: errors.New("record not found")}
	calls := 0
	sys := credential.NewBoundSystem(credential.BoundSystemOptions{
		Resolver:    credential.NewResolver(repo),
		Tokens:      tokens,
		SysCode:     "sys",
		NotBoundMsg: "未绑定",
		Authorize:   func(context.Context, string) error { return nil },
		Login:       loginOnce(&calls, 0),
	})

	cred, err := sys.EnsureCookies(context.Background(), "u1", false)
	if err != nil {
		t.Fatal(err)
	}
	if cred["tk"] != "cached" || calls != 0 {
		t.Fatalf("got cookies %v, login calls %d", cred, calls)
	}
}
