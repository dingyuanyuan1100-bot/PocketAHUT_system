package credential

import (
	"context"

	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/session"
)

// LoginFunc 建立上游凭证的登录函数（缓存 miss 或 force 重登时调用）。
type LoginFunc func(ctx context.Context, userID string) (*session.CachedCredential, error)

// BoundSystem 已绑定子系统的一次凭证入口：把 sysCode、未绑定文案、token 缓存、
// 绑定 authority 校验收敛到一处，callers 只需给 userID 与 force。
//
// 不变量（此前散在各 service 的 cacheGuard 闭包里）：Redis token 只是性能层，
// 复用缓存前必须确认 DB 绑定仍然存在；cache miss / force 登录路径由 loginFn
// 自身解析绑定凭证，天然完成同一校验，不重复查库。
//
// 并发语义：同 userID 并发 Ensure 合并为一次登录（session.CredentialManager singleflight）。
type BoundSystem struct {
	resolver    *Resolver
	mgr         *session.CredentialManager
	sysCode     string
	notBoundMsg string
	login       LoginFunc
}

// NewBoundSystem 组装已绑定子系统凭证入口。tokens 为按 sysCode 存取的 token 仓储。
func NewBoundSystem(resolver *Resolver, tokens session.TokenCredentialRepo, sysCode, notBoundMsg string, login LoginFunc) *BoundSystem {
	return &BoundSystem{
		resolver:    resolver,
		mgr:         session.NewSysCredentialManager(sysCode, tokens),
		sysCode:     sysCode,
		notBoundMsg: notBoundMsg,
		login:       login,
	}
}

// Ensure 返回有效凭证：缓存命中则校验绑定仍有效后复用，miss 或 force=true 时登录并回写。
func (b *BoundSystem) Ensure(ctx context.Context, userID string, force bool) (*session.CachedCredential, error) {
	return b.mgr.EnsureWithCacheGuard(ctx, userID, force, func(ctx context.Context) error {
		return b.resolver.RequireBinding(ctx, userID, b.sysCode, b.notBoundMsg)
	}, func(ctx context.Context) (*session.CachedCredential, error) {
		return b.login(ctx, userID)
	})
}

// EnsureCookies 是 Ensure 的 cookie 视图，登录失败/未绑定错误原样返回。
func (b *BoundSystem) EnsureCookies(ctx context.Context, userID string, force bool) (map[string]string, error) {
	cred, err := b.Ensure(ctx, userID, force)
	if err != nil {
		return nil, err
	}
	return cred.Cookies, nil
}

// SaveCookies 直接回写凭证缓存（绑定成功、会话更新等不经过登录的场景）。
func (b *BoundSystem) SaveCookies(ctx context.Context, userID string, cookies map[string]string) error {
	return b.mgr.Save(ctx, userID, &session.CachedCredential{Cookies: cookies})
}

// SaveBinding 加密保存子系统账号密码绑定。
func (b *BoundSystem) SaveBinding(ctx context.Context, userID, account, password string) *apperror.AppError {
	return b.resolver.Save(ctx, userID, b.sysCode, account, password)
}

// Resolve 解析绑定账号密码（登录/上游重登时需要原始凭证）。
func (b *BoundSystem) Resolve(ctx context.Context, userID string) (string, string, error) {
	return b.resolver.ResolveByUserID(ctx, userID, b.sysCode, b.notBoundMsg)
}
