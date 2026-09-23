package credential

import (
	"context"

	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/session"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
)

// LoginFunc 向上游系统建立凭证。
type LoginFunc func(ctx context.Context, userID, account, password string) (*session.CachedCredential, error)

// BoundSystemOptions 已绑定子系统凭证入口的组装参数。
type BoundSystemOptions struct {
	Resolver    *Resolver
	Tokens      session.TokenCredentialRepo
	SysCode     string
	NotBoundMsg string
	Login       LoginFunc
	AuthSysCode string
}

// BoundSystem 已绑定子系统的一次凭证入口：context 凭证 + Redis session 缓存。
// 服务端不再持有用户密码，凭证由前端设备通过请求头注入。
type BoundSystem struct {
	mgr         *session.CredentialManager
	resolver    *Resolver
	sysCode     string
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
		resolver:    opts.Resolver,
		sysCode:     opts.SysCode,
		authSysCode: authSysCode,
		notBoundMsg: opts.NotBoundMsg,
		login:       opts.Login,
	}
}

// Ensure 返回有效凭证：缓存命中直接复用，miss 时从 context 取凭证登录并回写。
func (b *BoundSystem) Ensure(ctx context.Context, userID string, force bool) (*session.CachedCredential, error) {
	return b.ensure(ctx, userID, force, nil)
}

// EnsureResolved 复用调用方已解析的绑定行（仅用于 VpnEnabled 判断）。
func (b *BoundSystem) EnsureResolved(ctx context.Context, binding *extSysUserDB.SysUser, force bool) (*session.CachedCredential, error) {
	return b.ensure(ctx, binding.UserID, force, binding)
}

func (b *BoundSystem) ensure(ctx context.Context, userID string, force bool, _ *extSysUserDB.SysUser) (*session.CachedCredential, error) {
	// 缓存命中时也检查凭证是否仍在 context 中（绑定已删除时不应复用旧缓存）
	guard := func(ctx context.Context) error {
		return b.resolver.RequireBinding(ctx, userID, b.authSysCode, b.notBoundMsg)
	}
	return b.mgr.EnsureWithCacheGuard(ctx, userID, force, guard, func(ctx context.Context) (*session.CachedCredential, error) {
		account, password, err := b.resolveBinding(ctx, userID)
		if err != nil {
			return nil, err
		}
		return b.login(ctx, userID, account, password)
	})
}

// resolveBinding 从 context 读前端注入的凭证。
func (b *BoundSystem) resolveBinding(ctx context.Context, _ string) (string, string, error) {
	// 先查 authSysCode，再查 sysCode（处理二者不一致的情况）
	if creds := SystemCredsFromContext(ctx, b.authSysCode); creds != nil {
		return creds.Account, creds.Password, nil
	}
	if b.sysCode != b.authSysCode {
		if creds := SystemCredsFromContext(ctx, b.sysCode); creds != nil {
			return creds.Account, creds.Password, nil
		}
	}
	return "", "", errNotBound(b.notBoundMsg)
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
func (b *BoundSystem) Resolve(ctx context.Context, userID string) (string, string, error) {
	return b.resolveBinding(ctx, userID)
}

// SaveBinding 已废弃（密码不再落库）。保留签名以兼容编译。
func (b *BoundSystem) SaveBinding(_ context.Context, _, _, _ string) *apperror.AppError {
	return nil
}
