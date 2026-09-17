package credential

import (
	"context"

	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/session"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
)

// LoginFunc 向上游系统建立凭证。
// account/password 为本模块已解析并解密的绑定账密；实现只负责向上游认证，不重复查库。
type LoginFunc func(ctx context.Context, userID, account, password string) (*session.CachedCredential, error)

// BoundSystemOptions 已绑定子系统凭证入口的组装参数。
type BoundSystemOptions struct {
	// Resolver 绑定凭证解析器。
	Resolver *Resolver
	// Tokens 按 sysCode 存取的 token 仓储。
	Tokens session.TokenCredentialRepo
	// SysCode 凭证缓存槽位（sys_user.sys_code 取值）。
	SysCode string
	// NotBoundMsg 未绑定时给用户的完整文案。
	NotBoundMsg string
	// Login 建立上游凭证（缓存 miss 或 force=true 时调用）。
	Login LoginFunc
	// AuthSysCode 授权来源 sysCode；为空时取 SysCode。
	// 仅当凭证的授权来自另一个系统的绑定（如电费凭据由智慧校园绑定授权）时才需要。
	AuthSysCode string
}

// BoundSystem 已绑定子系统的一次凭证入口：把 sysCode、未绑定文案、token 缓存、
// 绑定 authority 校验与账密解析收敛到一处，callers 只需给 userID 与 force。
//
// 不变量：Redis token 只是性能层，复用缓存前必须确认 DB 绑定仍然存在。绑定解析收口在
// 本模块——缓存命中只做存在性校验（不解密），miss/force 才解析账密交给 Login，两条
// 路径各查库一次，不重复。
//
// 并发语义：同 userID 并发 Ensure 合并为一次登录（session.CredentialManager singleflight）。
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

// Ensure 返回有效凭证：缓存命中则校验绑定仍有效后复用，miss 或 force=true 时登录并回写。
func (b *BoundSystem) Ensure(ctx context.Context, userID string, force bool) (*session.CachedCredential, error) {
	return b.ensure(ctx, userID, force, nil)
}

// EnsureResolved 复用调用方已在同一请求内确认存在的绑定行，跳过缓存命中时的重复存在性查询。
// 仅当调用方为自身路由/分支已解析过绑定（如教务 VpnEnabled 路由）时使用。
func (b *BoundSystem) EnsureResolved(ctx context.Context, binding *extSysUserDB.SysUser, force bool) (*session.CachedCredential, error) {
	return b.ensure(ctx, binding.UserID, force, binding)
}

// ensure 收敛两条路径：缓存复用前校验 authority（调用方已给绑定行时免去该查询），
// 登录前解析账密。
func (b *BoundSystem) ensure(ctx context.Context, userID string, force bool, resolved *extSysUserDB.SysUser) (*session.CachedCredential, error) {
	var guard func(context.Context) error
	if resolved == nil {
		guard = func(ctx context.Context) error {
			return b.resolver.RequireBinding(ctx, userID, b.authSysCode, b.notBoundMsg)
		}
	}
	return b.mgr.EnsureWithCacheGuard(ctx, userID, force, guard, func(ctx context.Context) (*session.CachedCredential, error) {
		account, password, err := b.resolveBinding(ctx, userID, resolved)
		if err != nil {
			return nil, err
		}
		return b.login(ctx, userID, account, password)
	})
}

// resolveBinding 取绑定账密：调用方已给绑定行时直接解密，否则按 authority sysCode 查询后解密。
func (b *BoundSystem) resolveBinding(ctx context.Context, userID string, resolved *extSysUserDB.SysUser) (string, string, error) {
	if resolved != nil {
		return ResolveSysUserCreds(resolved)
	}
	return b.resolver.ResolveByUserID(ctx, userID, b.authSysCode, b.notBoundMsg)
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

// Resolve 解析绑定账号密码（上游重登等需要原始凭证的场景）。
func (b *BoundSystem) Resolve(ctx context.Context, userID string) (string, string, error) {
	return b.resolver.ResolveByUserID(ctx, userID, b.authSysCode, b.notBoundMsg)
}
