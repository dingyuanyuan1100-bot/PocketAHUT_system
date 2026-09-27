package credential

import (
	"context"

	"github.com/domye/campus/pkg/session"
)

// LoginFunc 向上游系统建立凭证。
type LoginFunc func(ctx context.Context, userID, account, password string) (*session.CachedCredential, error)

// BoundSystemOptions 已绑定子系统凭证入口的组装参数。
type BoundSystemOptions struct {
	Tokens      session.TokenCredentialRepo
	SysCode     string
	NotBoundMsg string
	Login       LoginFunc
	AuthSysCode string
}

// BoundSystem 已绑定子系统的一次凭证入口：context 凭证 + Redis session 缓存。
type BoundSystem struct {
	mgr         *session.CredentialManager
	authSysCode string
	notBoundMsg string
	login       LoginFunc
}

// NewBoundSystem 组装已绑定子系统凭证入口。
func NewBoundSystem(opts BoundSystemOptions) *BoundSystem {
	authSysCode := opts.AuthSysCode
	if authSysCode == "" {
		authSysCode = opts.SysCode
	}
	return &BoundSystem{
		mgr:         session.NewSysCredentialManager(opts.SysCode, opts.Tokens),
		authSysCode: authSysCode,
		notBoundMsg: opts.NotBoundMsg,
		login:       opts.Login,
	}
}

// Ensure 返回有效凭证：缓存命中直接复用，miss 时从 context 取凭证登录并回写。
// 解绑时由调用方清 Redis 缓存，防止旧 session 被复用。
func (b *BoundSystem) Ensure(ctx context.Context, userID string, force bool) (*session.CachedCredential, error) {
	return b.mgr.Ensure(ctx, userID, force, func(ctx context.Context) (*session.CachedCredential, error) {
		account, password, err := b.resolveBinding(ctx)
		if err != nil {
			return nil, err
		}
		return b.login(ctx, userID, account, password)
	})
}

// resolveBinding 从 context 读前端注入的凭证。
// 只查 authSysCode（授权来源）：前端按子系统 key 显式发送凭证，
// 不存在“按业务子系统 key 发送授权凭证”的场景。
func (b *BoundSystem) resolveBinding(ctx context.Context) (string, string, error) {
	creds, err := Require(ctx, b.authSysCode, b.notBoundMsg)
	if err != nil {
		return "", "", err
	}
	return creds.Account, creds.Password, nil
}

// EnsureCookies 是 Ensure 的 cookie 视图。
func (b *BoundSystem) EnsureCookies(ctx context.Context, userID string, force bool) (map[string]string, error) {
	cred, err := b.Ensure(ctx, userID, force)
	if err != nil {
		return nil, err
	}
	return cred.Cookies, nil
}

// SaveCookies 直接回写凭证缓存。
func (b *BoundSystem) SaveCookies(ctx context.Context, userID string, cookies map[string]string) error {
	return b.mgr.Save(ctx, userID, &session.CachedCredential{Cookies: cookies})
}

// Resolve 解析绑定凭证（从 context）。
// userID 仅作调用方语义保留，凭证来源与用户无关（前端设备持有）。
func (b *BoundSystem) Resolve(ctx context.Context, userID string) (string, string, error) {
	return b.resolveBinding(ctx)
}
