package credential_test

import (
	"context"
	"errors"
	"testing"

	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/credential"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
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

var _ client.TokenCredentialRepo = (*memTokenRepo)(nil)

func newBoundSystem(t *testing.T, repo *mockRepo, tokens *memTokenRepo, login credential.LoginFunc) *credential.BoundSystem {
	t.Helper()
	return credential.NewBoundSystem(credential.NewResolver(repo), tokens, "sys", "未绑定", login)
}

func loginOnce(calls *int, count int) credential.LoginFunc {
	return func(_ context.Context, _ string) (*client.CachedCredential, error) {
		*calls++
		return &client.CachedCredential{Cookies: map[string]string{"tk": "new"}}, nil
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
