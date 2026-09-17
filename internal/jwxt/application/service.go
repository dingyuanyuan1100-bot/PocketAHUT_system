package application

import (
	"context"
	"net/url"

	"github.com/domye/campus/internal/credential"
	jwxtDomain "github.com/domye/campus/internal/jwxt/domain"
	"github.com/domye/campus/internal/shared/oplog"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/ttlcache"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
	jwxtCache "github.com/domye/campus/storage/redis/jwxt"
	"golang.org/x/sync/singleflight"
)

// JwxtGateway 教务系统 HTTP 接口，只负责单次请求，不包含会话管理
type JwxtGateway interface {
	JwxtLogin(ctx context.Context, sysUserAccount, password string) (map[string]string, error)
	DoRequest(ctx context.Context, cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error)
	Logout(ctx context.Context, cookies map[string]string) error
}

// VpnAdapter 教务系统 VPN 能力（由 vpncas 包的 JwxtAdapter 实现）。
// 封装 jwxt 特有的登录与业务请求编排，jwxt 模块不感知 VPN 细节。
type VpnAdapter interface {
	LoginVPN(ctx context.Context, userID, sysUserAccount, password, vpnUser, vpnPass string) (map[string]string, error)
	JwxtRequest(ctx context.Context, req jwxtDomain.JwxtProxyRequest) ([]byte, error)
}

// VpnAppAdapter VPN jwxtapp 代理能力（由 vpncas 包的 adapter 实现）。
type VpnAppAdapter interface {
	LoginJwxtApp(ctx context.Context, userID, vpnUser, vpnPass string) (string, error)
	JwxtAppRequest(ctx context.Context, userID, vpnUser, vpnPass, path string, params url.Values, token string) ([]byte, error)
}

// notBoundJwxt 未绑定教务系统的统一文案。
const notBoundJwxt = "未绑定教务系统"

// Service 教务系统业务层，负责会话管理和请求编排
type Service struct {
	jwxtClient    JwxtGateway
	vpnSession    vpncasApp.VpnSessionManager // nil 表示直连模式
	vpnAdapter    VpnAdapter                  // 教务系统 VPN 登录 adapter
	vpnAppAdapter VpnAppAdapter               // jwxtapp 代理 adapter
	credResolver  *credential.Resolver
	sysCredRepo   extSysUserCache.SysCredentialRepoInterface
	jwxtCacheRepo jwxtCache.JwxtCacheRepoInterface
	sys           *credential.BoundSystem
	forceVpn      bool
	recorder      oplog.Recorder

	tokenCache *ttlcache.Cache[string]
	tokenGroup singleflight.Group
}

// NewService 新建教务系统服务
// vpnSession 为 nil 时走直连，非 nil 时走 VPN 代理。
func NewService(jwxtClient JwxtGateway, vpnSession vpncasApp.VpnSessionManager, vpnAdapter VpnAdapter, vpnAppAdapter VpnAppAdapter, credResolver *credential.Resolver, sysCredRepo extSysUserCache.SysCredentialRepoInterface, jwxtCacheRepo jwxtCache.JwxtCacheRepoInterface, forceVpn bool, recorder oplog.Recorder) *Service {
	s := &Service{
		jwxtClient:    jwxtClient,
		vpnSession:    vpnSession,
		vpnAdapter:    vpnAdapter,
		vpnAppAdapter: vpnAppAdapter,
		credResolver:  credResolver,
		sysCredRepo:   sysCredRepo,
		jwxtCacheRepo: jwxtCacheRepo,
		forceVpn:      forceVpn,
		recorder:      recorder,
		tokenCache:    ttlcache.New[string](jwxtAppTokenCacheMax),
	}
	// 教务会话缓存：登录入口统一收敛到 BoundSystem。
	// 直连路径由调用方传入已解析的绑定行（EnsureResolved），缓存复用前不重复查库。
	s.sys = credential.NewBoundSystem(credential.BoundSystemOptions{
		Resolver:    credResolver,
		Tokens:      extSysUserCache.TokenRepo{Inner: sysCredRepo},
		SysCode:     extSysUserCache.JwxtSysCode,
		NotBoundMsg: notBoundJwxt,
		Login:       s.loginWithLog,
	})
	return s
}

// ---------- 通用请求入口 ----------

// JwxtRequest 通用请求（自动 session 管理 + 重试，VPN/直连自适应）
// 一次解析 jwxt 绑定（含 vpn_enabled 开关），按需分发 VPN/直连，避免同一请求重复查库。
func (s *Service) JwxtRequest(ctx context.Context, userID, method, path string, params map[string]string) ([]byte, error) {
	if s.forceVpn && s.vpnSession != nil {
		return s.jwxtRequestViaVPN(ctx, userID, method, path, params)
	}

	sysUser, err := s.credResolver.GetBinding(ctx, userID, extSysUserCache.JwxtSysCode)
	if err != nil {
		return nil, apperror.NewAppError(apperror.ErrCodeNotBound, notBoundJwxt)
	}

	if s.vpnSession != nil && sysUser.VpnEnabled != nil && *sysUser.VpnEnabled {
		return s.jwxtRequestViaVPNWithUser(ctx, sysUser, method, path, params)
	}
	return s.jwxtRequestDirectWithUser(ctx, sysUser, method, path, params)
}
