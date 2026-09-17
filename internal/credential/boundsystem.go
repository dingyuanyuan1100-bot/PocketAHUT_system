package credential

import (
	"context"

	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/session"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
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
	authorize   func(ctx context.Context, userID string) error
	login       LoginFunc
}

// BoundSystemOptions 已绑定子系统凭证入口的组装参数。
type BoundSystemOptions struct {
	// Resolver 绑定凭证解析器。
	Resolver *Resolver
	// Tokens 按 sysCode 存取的 token 仓储。
	Tokens session.TokenCredentialRepo
	// SysCode 凭证缓存槽位与默认授权来源（sys_user.sys_code 取值）。
	SysCode string
	// NotBoundMsg 未绑定时给用户的完整文案。
	NotBoundMsg string
	// Login 建立上游凭证（缓存 miss 或 force 时调用）。
	Login LoginFunc
	// Authorize 复用缓存前的 authority 校验；nil 时默认要求 SysCode 绑定仍存在。
	// 仅当凭证的授权来源不是本系统绑定时才需要（如电费凭据由智慧校园绑定授权）。
	Authorize func(ctx context.Context, userID string) error
}

// NewBoundSystem 组装已绑定子系统凭证入口。
func NewBoundSystem(opts BoundSystemOptions) *BoundSystem {
	authorize := opts.Authorize
	if authorize == nil {
		authorize = func(ctx context.Context, userID string) error {
			return opts.Resolver.RequireBinding(ctx, userID, opts.SysCode, opts.NotBoundMsg)
		}
	}
	return &BoundSystem{
		resolver:    opts.Resolver,
		mgr:         session.NewSysCredentialManager(opts.SysCode, opts.Tokens),
		sysCode:     opts.SysCode,
		notBoundMsg: opts.NotBoundMsg,
		authorize:   authorize,
		login:       opts.Login,
	}
}

// EnsureOptions 凭证复用条件。
type EnsureOptions struct {
	// Force 跳过缓存强制重登（会话过期重试路径）。
	Force bool
	// Binding 调用方已确认存在的绑定行，用于免去重复的绑定查询与 authority 校验。
	// 必须与本 BoundSystem 的 sysCode 一致；nil 时由本模块自行查询并校验。
	Binding *extSysUserDB.SysUser
	// Valid 判断已缓存凭证的内容是否可用（例如 cookie 中必须含会话字段）。
	// 返回 false 时视为缓存不可用并强制重登一次，而不是报错。nil 表示不校验内容。
	Valid func(*session.CachedCredential) bool
}

// Ensure 返回有效凭证：缓存命中则校验绑定仍有效后复用，miss 或 force=true 时登录并回写。
func (b *BoundSystem) Ensure(ctx context.Context, userID string, force bool) (*session.CachedCredential, error) {
	return b.EnsureFor(ctx, userID, EnsureOptions{Force: force})
}

// EnsureFor 是 Ensure 的完整形态，额外接受调用方已持有的绑定行与缓存内容校验。
//
// 不变量：只有 authority 被证明后才允许复用缓存——自行查询绑定，或采纳调用方刚取得的
// 绑定行；force 与 cache miss 路径由 login 自身解析凭证，天然完成同一校验。
func (b *BoundSystem) EnsureFor(ctx context.Context, userID string, opts EnsureOptions) (*session.CachedCredential, error) {
	login := func(ctx context.Context) (*session.CachedCredential, error) {
		return b.login(ctx, userID)
	}

	cred, err := b.mgr.EnsureWithCacheGuard(ctx, userID, opts.Force, b.cacheGuard(userID, opts.Binding), login)
	if err != nil {
		return nil, err
	}
	if opts.Valid == nil || opts.Valid(cred) {
		return cred, nil
	}
	// 缓存内容不可用（多为历史脏数据）：按 force 重登一次重建，而不是把坏凭证交给调用方。
	return b.mgr.EnsureWithCacheGuard(ctx, userID, true, nil, login)
}

// cacheGuard 返回复用缓存前的 authority 校验；调用方已传入绑定行时无需再查库。
func (b *BoundSystem) cacheGuard(userID string, binding *extSysUserDB.SysUser) func(context.Context) error {
	if binding != nil {
		return nil
	}
	return func(ctx context.Context) error {
		return b.authorize(ctx, userID)
	}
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
