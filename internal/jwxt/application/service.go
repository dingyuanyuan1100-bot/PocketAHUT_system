package application

import (
	"context"
	"net/url"

	"github.com/domye/campus/internal/credential"
	jwxtDomain "github.com/domye/campus/internal/jwxt/domain"
	"github.com/domye/campus/internal/shared/oplog"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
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

// Service 教务系统业务层，负责会话管理和请求编排
type Service struct {
	jwxtClient    JwxtGateway
	vpnSession    vpncasApp.VpnSessionManager // nil 表示直连模式
	vpnAdapter    VpnAdapter                  // 教务系统 VPN 登录 adapter
	vpnAppAdapter VpnAppAdapter               // jwxtapp 代理 adapter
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
func NewService(jwxtClient JwxtGateway, vpnSession vpncasApp.VpnSessionManager, vpnAdapter VpnAdapter, vpnAppAdapter VpnAppAdapter, sysCredRepo extSysUserCache.SysCredentialRepoInterface, jwxtCacheRepo jwxtCache.JwxtCacheRepoInterface, forceVpn bool, recorder oplog.Recorder) *Service {
	s := &Service{
		jwxtClient:    jwxtClient,
		vpnSession:    vpnSession,
		vpnAdapter:    vpnAdapter,
		vpnAppAdapter: vpnAppAdapter,
		sysCredRepo:   sysCredRepo,
		jwxtCacheRepo: jwxtCacheRepo,
		forceVpn:      forceVpn,
		recorder:      recorder,
		tokenCache:    ttlcache.New[string](jwxtAppTokenCacheMax),
	}
	// 教务会话缓存：登录入口统一收敛到 BoundSystem。
	s.sys = credential.NewBoundSystem(credential.BoundSystemOptions{
		Tokens:  extSysUserCache.TokenRepo{Inner: sysCredRepo},
		SysCode: credential.JwxtSysCode,
		Login:   s.loginWithLog,
	})
	return s
}

// ---------- 通用请求入口 ----------

// JwxtRequest 通用请求（自动 session 管理 + 重试）。
// 路由只由配置开关 forceVpn 决定：开则走 VPN 代理，否则直连。
func (s *Service) JwxtRequest(ctx context.Context, userID, method, path string, params map[string]string) ([]byte, error) {
	if s.forceVpn && s.vpnSession != nil {
		return s.jwxtRequestViaVPN(ctx, userID, method, path, params)
	}

	// 直连路径的前置授权校验：context 里没有教务凭证即 NOT_BOUND。
	// BoundSystem.Ensure 的 cacheGuard 为空（缓存命中不复查授权），
	// 因此这里必须显式守一道，否则已解绑用户能继续复用 TTL 内的 Redis session。
	if _, err := credential.Require(ctx, credential.JwxtSysCode); err != nil {
		return nil, err
	}
	return s.jwxtRequestDirectWithUser(ctx, userID, method, path, params)
}
