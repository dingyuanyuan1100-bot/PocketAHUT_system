package application

import (
	"context"
	"fmt"
	"maps"
	"time"

	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/vpncas/cas"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	vpncasParser "github.com/domye/campus/internal/vpncas/infrastructure/parser"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/pkg/ttlcache"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
	"golang.org/x/sync/singleflight"
)

// Service VPN 核心业务层，仅负责会话管理、Cookie 同步、凭证持久化、代理请求编排。
// 外部系统登录逻辑由各 adapter 封装，Service 不包含任何外部系统语义。
type Service struct {
	vpnClient    VpnCasGateway
	casClient    cas.CASLoginer
	loginGroup   singleflight.Group
	credResolver *credential.Resolver

	// Cookie 同步短缓存：同一业务窗口内对同一目标系统只做一次 TriggerSession + /wengine-vpn/cookie。
	syncCache *ttlcache.Cache[map[string]string]
	syncGroup singleflight.Group
	syncTTL   time.Duration

	sysCredRepo extSysUserCache.SysCredentialRepoInterface
}

// cookieSyncCacheTTL Cookie 同步结果缓存有效期。
// 覆盖并发/短窗口内的重复同步；VPN 会话变化（重登）后最多等待一个 TTL 即重新同步。
const cookieSyncCacheTTL = 30 * time.Second

// NewService 创建 VPN 网关业务服务
func NewService(c VpnCasGateway, casClient cas.CASLoginer, credResolver *credential.Resolver, sysCredRepo extSysUserCache.SysCredentialRepoInterface) *Service {
	return &Service{
		vpnClient:    c,
		casClient:    casClient,
		credResolver: credResolver,
		sysCredRepo:  sysCredRepo,
		syncCache:    ttlcache.New[map[string]string](0),
		syncTTL:      cookieSyncCacheTTL,
	}
}

// 编译期断言：Service 实现 VpnSessionManager 接口
var _ VpnSessionManager = (*Service)(nil)

// VpnProxyService 通用 VPN 代理能力接口（供 news 等消费方依赖，避免直接依赖具体 Service）
type VpnProxyService interface {
	// ProxyRequest 通过 VPN 代理请求内部系统，遇会话过期自动重连
	ProxyRequest(ctx context.Context, system, userID, method, path string, queryParams, formBody, headers map[string]string) ([]byte, error)
	// DownloadFile 通过 VPN 下载文件（用于图片转 base64 等）
	DownloadFile(ctx context.Context, fileURL, userID string) ([]byte, error)
}

// 编译期断言：Service 实现 VpnProxyService 接口
var _ VpnProxyService = (*Service)(nil)

// GetLocation 执行一次不跟随重定向的 GET，返回响应头 Location（供 adapter 提取 CAS ticket）。
func (s *Service) GetLocation(ctx context.Context, cookies map[string]string, url string) (string, error) {
	return s.vpnClient.GetLocation(ctx, cookies, url)
}

// DeleteCredential 清除指定系统的凭证缓存。
func (s *Service) DeleteCredential(ctx context.Context, userID, sysCode string) error {
	return s.sysCredRepo.Delete(ctx, userID, sysCode)
}

// ---------- 公开方法 ----------

// LoginByCAS 通过 CAS 直连登录获取 idToken（智慧校园 JWT）。
// 不经 VPN 代理，直接与 CAS 服务器交互。serviceURL 为 CAS 回跳地址。
func (s *Service) LoginByCAS(ctx context.Context, username, password, serviceURL string) (string, error) {
	return s.casClient.LoginByCAS(ctx, username, password, serviceURL)
}

// Login 执行 VPN CAS 登录并将 cookies 持久化到 Redis
// userID 为后端缓存 key；sysUserAccount/password 用于上游登录。
func (s *Service) Login(ctx context.Context, userID, sysUserAccount, password string) error {
	cookies, err := s.vpnClient.LoginFlow(ctx, sysUserAccount, password)
	if err != nil {
		return err
	}
	return s.saveCookies(ctx, userID, cookies)
}

// SyncCookies 针对目标系统执行 Cookie 同步，自动处理 VPN 会话过期并重试
func (s *Service) SyncCookies(ctx context.Context, userID, sysUserAccount, password string, cookies map[string]string, host, scheme, path string) map[string]string {
	return s.cookieSync(ctx, userID, sysUserAccount, password, cookies, host, scheme, path, false)
}

// ForceSyncCookies 强制同步（跳过缓存），用于登录后 post-auth 场景
func (s *Service) ForceSyncCookies(ctx context.Context, userID, sysUserAccount, password string, cookies map[string]string, host, scheme, path string) map[string]string {
	return s.cookieSync(ctx, userID, sysUserAccount, password, cookies, host, scheme, path, true)
}

// Bind 绑定 VPN CAS 账号（登录验证 + 保存凭证）
func (s *Service) Bind(ctx context.Context, userID, sysUserAccount, password string) (*vpncasDomain.VpnCasLoginResponse, *apperror.AppError) {
	if err := s.Login(ctx, userID, sysUserAccount, password); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeBindFailed, "智慧校园登录失败", err)
	}
	if appErr := s.credResolver.Save(ctx, userID, extSysUserCache.VpnCasSysCode, sysUserAccount, password); appErr != nil {
		return nil, appErr
	}
	return &vpncasDomain.VpnCasLoginResponse{Message: "智慧校园绑定成功"}, nil
}

// ProxyRequest 通过 VPN 代理请求内部系统，遇会话过期自动重连
func (s *Service) ProxyRequest(ctx context.Context, system, userID, method, path string, queryParams, formBody, headers map[string]string) ([]byte, error) {
	info, ok := vpncasDomain.VpnHashMapping[system]
	if !ok {
		return nil, fmt.Errorf("未知的系统标识: %s", system)
	}
	account, password, err := s.credResolver.ResolveByUserID(ctx, userID, extSysUserCache.VpnCasSysCode, "智慧校园未绑定")
	if err != nil {
		return nil, err
	}
	cookies, err := s.EnsureSession(ctx, userID, account, password)
	if err != nil {
		return nil, fmt.Errorf("智慧校园未登录: %w", err)
	}
	// 同步目标系统 cookie（news 消费方需要），合并结果显式传给 Proxy 首轮使用。
	if syncCookies := s.cookieSync(ctx, userID, account, password, cookies, info.Host, info.Protocol, "/", false); syncCookies != nil {
		maps.Copy(cookies, syncCookies)
	}
	vpnURL := vpncasDomain.BuildVpnURLWithParams(info.Host, path, info.Protocol, queryParams)
	return s.Proxy(ctx, VpnProxyRequest{
		UserID:   userID,
		VpnUser:  account,
		VpnPass:  password,
		Method:   method,
		URL:      vpnURL,
		FormBody: formBody,
		Headers:  headers,
		Cookies:  cookies,
	})
}

// DownloadFile 通过 VPN 下载文件（用于图片转 base64 等）
func (s *Service) DownloadFile(ctx context.Context, fileURL, userID string) ([]byte, error) {
	account, password, err := s.credResolver.ResolveByUserID(ctx, userID, extSysUserCache.VpnCasSysCode, "智慧校园未绑定")
	if err != nil {
		return nil, err
	}
	// DownloadFile 不引入 cookieSync（与改造前一致），会话由 Proxy 循环内部 EnsureSession 保障。
	return s.Proxy(ctx, VpnProxyRequest{
		UserID:  userID,
		VpnUser: account,
		VpnPass: password,
		Method:  "GET",
		URL:     fileURL,
	})
}

// ---------- 内部：Cookie 同步 ----------

// cookieSync 针对目标系统执行 Cookie 同步：带短 TTL 缓存并按 key 合并并发（singleflight）。
// force=true 时跳过缓存读（登录流程 post-auth 必须拿到登录后的新 cookie，不能命中 pre-auth 缓存），
// 同步结果仍会更新普通缓存，供后续业务请求复用。
func (s *Service) cookieSync(ctx context.Context, userID, account, password string, cookies map[string]string, host, scheme, path string, force bool) map[string]string {
	cacheKey := cookieSyncCacheKey(account, host, scheme, path)
	if !force {
		if synced := s.cachedCookieSync(cacheKey); synced != nil {
			maps.Copy(cookies, synced)
			return synced
		}
	}

	// singleflight 合并并发 miss：同一目标系统同一时间只允许一次上游同步。
	// force 使用独立 flight key，不与普通同步合并（语义要求强制请求上游）。
	flightKey := cacheKey
	if force {
		flightKey = "force:" + cacheKey
	}
	v, _, _ := s.syncGroup.Do(flightKey, func() (any, error) {
		// 等待期间可能已有其他请求写入缓存，二次检查避免重复同步（force 跳过）。
		if !force {
			if synced := s.cachedCookieSync(cacheKey); synced != nil {
				return synced, nil
			}
		}
		synced := s.doCookieSync(ctx, userID, account, password, cookies, host, scheme, path)
		if len(synced) == 0 {
			// 空结果视为异常，不缓存，下次调用继续尝试。
			return nil, nil
		}
		s.storeCookieSync(cacheKey, synced)
		return synced, nil
	})
	if v == nil {
		return nil
	}
	synced, ok := v.(map[string]string)
	if !ok {
		logger.SysError(fmt.Sprintf("vpncas: cookie 同步结果类型异常: %T", v))
		return nil
	}
	maps.Copy(cookies, synced)
	return synced
}

// cachedCookieSync 读取未过期的 Cookie 同步缓存（TTL 过期由 ttlCache 惰性处理）。
func (s *Service) cachedCookieSync(key string) map[string]string {
	synced, ok := s.syncCache.Get(key, time.Now(), s.syncTTL)
	if !ok {
		return nil
	}
	return synced
}

// storeCookieSync 写入 Cookie 同步缓存。
func (s *Service) storeCookieSync(key string, synced map[string]string) {
	s.syncCache.Set(key, synced, time.Now(), s.syncTTL)
}

// doCookieSync 实际执行一次 Cookie 同步（不含缓存与并发合并）。
func (s *Service) doCookieSync(ctx context.Context, userID, account, password string, cookies map[string]string, host, scheme, path string) map[string]string {
	if _, ok := cookies["wrdvpn_upstream_ip"]; !ok {
		cookies["wrdvpn_upstream_ip"] = vpncasDomain.VpnUpstreamIPDefault
	}
	s.vpnClient.TriggerSession(ctx, cookies, host, scheme)

	body, err := s.vpnClient.CookieSyncRequest(ctx, cookies, host, scheme, path)
	if err != nil {
		logger.SysLog(fmt.Sprintf("[VPN] Cookie 同步请求失败: %v", err))
		return nil
	}


	if vpncasDomain.IsVpnLoginPage(body) {
		logger.SysLog("[VPN] CookieSync 检测到登录页，重新登录")
		if err := s.refreshCookies(ctx, userID, account, password, cookies); err != nil {
			logger.SysLog(fmt.Sprintf("[VPN] 重新登录失败: %v", err))
			return nil
		}
		body, err = s.vpnClient.CookieSyncRequest(ctx, cookies, host, scheme, path)
		if err != nil || vpncasDomain.IsVpnLoginPage(body) {
			return nil
		}
	}

	result := vpncasParser.ParseCookieSyncResponse(body)
	if len(result) > 0 {
		maps.Copy(cookies, result)
		if err := s.saveCookies(ctx, userID, cookies); err != nil {
			logger.SysLog(fmt.Sprintf("[VPN] 保存 Cookie 同步结果失败: %v", err))
		}
	}
	return result
}

// cookieSyncCacheKey Cookie 同步缓存 key：账号 + 目标系统（host/scheme/path）。
func cookieSyncCacheKey(account, host, scheme, path string) string {
	return account + "|" + host + "|" + scheme + "|" + path
}
