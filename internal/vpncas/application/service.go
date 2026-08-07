package application

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/domye/campus/internal/client"
	infrastructure "github.com/domye/campus/internal/shared/infrastructure"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	vpncasParser "github.com/domye/campus/internal/vpncas/infrastructure/parser"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/logger"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
	"golang.org/x/sync/singleflight"
)

// Service VPN 网关业务层，负责会话管理、凭证持久化、请求重试等编排
type Service struct {
	vpnClient      client.VpnCasGateway
	loginGroup     singleflight.Group
	extSysUserRepo *extSysUserDB.ExtUserRepo

	// Cookie 同步短缓存：同一业务窗口内对同一目标系统只做一次 TriggerSession + /wengine-vpn/cookie。
	syncMu    sync.Mutex
	syncCache map[string]syncCacheEntry
	syncGroup singleflight.Group
	syncTTL   time.Duration

	sysCredRepo extSysUserCache.SysCredentialRepoInterface
}

// syncCacheEntry Cookie 同步缓存条目。
type syncCacheEntry struct {
	cookies map[string]string
	at      time.Time
}

// cookieSyncCacheTTL Cookie 同步结果缓存有效期。
// 覆盖并发/短窗口内的重复同步；VPN 会话变化（重登）后最多等待一个 TTL 即重新同步。
const cookieSyncCacheTTL = 30 * time.Second

// NewService 创建 VPN 网关业务服务
func NewService(c client.VpnCasGateway, extSysUserRepo *extSysUserDB.ExtUserRepo, sysCredRepo extSysUserCache.SysCredentialRepoInterface) *Service {
	return &Service{
		vpnClient:      c,
		extSysUserRepo: extSysUserRepo,
		sysCredRepo:    sysCredRepo,
		syncCache:      make(map[string]syncCacheEntry),
		syncTTL:        cookieSyncCacheTTL,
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

// ---------- 公开方法 ----------

// Login 执行 VPN CAS 登录并将 cookies 持久化到 Redis
func (s *Service) Login(ctx context.Context, sysUserAccount, password string) error {
	cookies, err := s.vpnClient.LoginFlow(ctx, sysUserAccount, password)
	if err != nil {
		return err
	}
	return s.saveCookies(ctx, sysUserAccount, cookies)
}

// EnsureSession 确保有效的 VPN 会话，返回当前 cookies（singleflight 防并发）
func (s *Service) EnsureSession(ctx context.Context, sysUserAccount, password string) (map[string]string, error) {
	return s.ensureSession(ctx, sysUserAccount, password)
}

// SyncCookies 针对目标系统执行 Cookie 同步，自动处理 VPN 会话过期并重试
func (s *Service) SyncCookies(ctx context.Context, sysUserAccount, password string, cookies map[string]string, host, scheme, path string) map[string]string {
	return s.cookieSyncWithCookies(ctx, sysUserAccount, password, cookies, host, scheme, path)
}

// Bind 绑定 VPN CAS 账号（登录验证 + 保存凭证）
func (s *Service) Bind(ctx context.Context, userID, sysUserAccount, password string) (*vpncasDomain.VpnCasLoginResponse, *apperror.AppError) {
	if err := s.Login(ctx, sysUserAccount, password); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeBindFailed, "智慧校园登录失败", err)
	}
	encryptedPwd, err := infrastructure.EncryptSysPassword(password)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "密码加密失败", err)
	}
	if err := s.extSysUserRepo.UpsertSysUser(ctx, userID, extSysUserCache.VpnCasSysCode, sysUserAccount, encryptedPwd); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeDBError, "保存绑定信息失败", err)
	}
	return &vpncasDomain.VpnCasLoginResponse{Message: "智慧校园绑定成功"}, nil
}

// ProxyRequest 通过 VPN 代理请求内部系统，遇会话过期自动重连
func (s *Service) ProxyRequest(ctx context.Context, system, userID, method, path string, queryParams, formBody, headers map[string]string) ([]byte, error) {
	info, ok := vpncasDomain.VpnHashMapping[system]
	if !ok {
		return nil, fmt.Errorf("未知的系统标识: %s", system)
	}
	account, password, err := s.resolveCreds(ctx, userID)
	if err != nil {
		return nil, err
	}
	cookies, err := s.ensureSession(ctx, account, password)
	if err != nil {
		return nil, fmt.Errorf("智慧校园未登录: %w", err)
	}
	return s.requestWithSync(ctx, account, password, cookies, info, method, path, queryParams, formBody, headers)
}

// DownloadFile 通过 VPN 下载文件（用于图片转 base64 等）
func (s *Service) DownloadFile(ctx context.Context, fileURL, userID string) ([]byte, error) {
	account, password, err := s.resolveCreds(ctx, userID)
	if err != nil {
		return nil, err
	}
	cookies, err := s.ensureSession(ctx, account, password)
	if err != nil {
		return nil, fmt.Errorf("智慧校园未登录: %w", err)
	}
	return s.proxyWithRelogin(ctx, account, password, cookies, "GET", fileURL, nil, nil)
}

// LoginVPN 完成 VPN 侧登录（SSO 优先，表单回退），返回合并 cookies
// 供 jwxt 绑定与重登使用；password 为空时仅走 SSO（forceVpn 仅 VPN 绑定场景）
func (s *Service) LoginVPN(ctx context.Context, sysUserAccount, password string) (map[string]string, error) {
	vpnUser, vpnPass, err := s.vpnCredsByUsername(ctx, sysUserAccount)
	if err != nil {
		return nil, err
	}
	return s.loginVPNWithCreds(ctx, sysUserAccount, password, vpnUser, vpnPass)
}

// LoginJwxtApp 通过 CAS SSO 自动登录 jwxtapp，返回 HS512 JWT token
// 复用现有 VPN 会话（EnsureSession），不修改已有 jwxt 逻辑。
// 若旧 VPN ticket 已失效导致 loginSso 未返回 token，强制重登后重试一次。
func (s *Service) LoginJwxtApp(ctx context.Context, vpnUser, vpnPass string) (string, error) {
	vpnCookies, err := s.EnsureSession(ctx, vpnUser, vpnPass)
	if err != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeUpstreamError, "智慧校园登录失败", err)
	}
	token, err := s.loginViaJwxtAppSSO(ctx, vpnCookies)
	if err == nil {
		return token, nil
	}
	// 旧会话失效：强制重登后重试一次
	if rerr := s.reLogin(ctx, vpnUser, vpnPass); rerr != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeUpstreamError, "jwxtapp 登录失败", rerr)
	}
	freshCookies, cerr := s.loadCookies(ctx, vpnUser)
	if cerr != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeUpstreamError, "jwxtapp 登录失败", cerr)
	}
	token, retryErr := s.loginViaJwxtAppSSO(ctx, freshCookies)
	if retryErr != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeUpstreamError, "jwxtapp SSO 登录失败", retryErr)
	}
	return token, nil
}

// JwxtAppRequest 通过 VPN 代理访问 jwxtapp 业务 API
// 参数走 URL query，token 走 header；响应 code=401 时重登一次并重试。
func (s *Service) JwxtAppRequest(ctx context.Context, vpnUser, vpnPass, path string, params url.Values, token string) ([]byte, error) {
	vpnCookies, err := s.EnsureSession(ctx, vpnUser, vpnPass)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "智慧校园登录失败", err)
	}

	body, err := s.jwxtAppPost(ctx, vpnCookies, path, params, token)
	if err != nil {
		return nil, err
	}
	// token 过期：重登一次
	if isJwxtAppUnauthorized(body) {
		freshToken, terr := s.LoginJwxtApp(ctx, vpnUser, vpnPass)
		if terr != nil {
			return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "jwxtapp token 刷新失败", terr)
		}
		body, err = s.jwxtAppPost(ctx, vpnCookies, path, params, freshToken)
		if err != nil {
			return nil, err
		}
	}
	return body, nil
}

// jwxtAppPost 单次 jwxtapp POST 请求（不含重登）
func (s *Service) jwxtAppPost(ctx context.Context, vpnCookies map[string]string, path string, params url.Values, token string) ([]byte, error) {
	base := fmt.Sprintf("%s/%s/%s%s%s", client.VpnCasBaseURL, vpncasDomain.JwxtAppScheme, vpncasDomain.DomainToVpnHash(vpncasDomain.JwxtAppHost), vpncasDomain.JwxtAppBasePath, path)
	if len(params) > 0 {
		base += "?" + params.Encode()
	}
	body, err := s.vpnClient.ProxyRequest(ctx, "POST", base, vpnCookies, nil, map[string]string{
		"token":         token,
		"Content-Type":  "application/x-www-form-urlencoded;charset=UTF-8",
		"Cache-Control": "no-cache",
	})
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "jwxtapp 请求失败", err)
	}
	return body, nil
}

// isJwxtAppUnauthorized 判断 jwxtapp 响应是否 token 失效
func isJwxtAppUnauthorized(body []byte) bool {
	var resp struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return false
	}
	return resp.Code == "401"
}

// loginVPNWithCreds 使用已解析的 VPN 凭证完成 VPN 登录（SSO 优先，表单回退）
func (s *Service) loginVPNWithCreds(ctx context.Context, sysUserAccount, password, vpnUser, vpnPass string) (map[string]string, error) {
	vpnCookies, err := s.EnsureSession(ctx, vpnUser, vpnPass)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "智慧校园登录失败", err)
	}

	// 优先走 SSO 自动登录（cas.ahut.edu.cn），免 jwxt 密码
	if ssoCookies, ssoErr := s.loginViaSSO(ctx, vpnUser, vpnPass, vpnCookies); ssoErr == nil {
		return ssoCookies, nil
	} else {
		logger.SysLog(fmt.Sprintf("[VPN] SSO 自动登录失败: %v", ssoErr))
	}

	// 无 jwxt 密码（forceVpn 仅 VPN 绑定场景）时不再回退表单，避免无限重试
	if password == "" {
		return nil, apperror.NewAppError(apperror.ErrCodeUpstreamError, "SSO 自动登录失败")
	}

	return s.loginViaForm(ctx, sysUserAccount, password, vpnUser, vpnPass, vpnCookies)
}

// ---------- 内部：Cookie 同步 ----------

// cookieSyncWithCookies 针对目标系统执行 Cookie 同步：带短 TTL 缓存并按 key 合并并发（singleflight）。
func (s *Service) cookieSyncWithCookies(ctx context.Context, account, password string, cookies map[string]string, host, scheme, path string) map[string]string {
	return s.cookieSync(ctx, account, password, cookies, host, scheme, path, false)
}

// cookieSyncForce 强制同步（跳过缓存读）：登录流程在认证前后对同一目标系统同步两次时，
// post-auth 同步必须拿到登录后的新 cookie，不能命中 pre-auth 缓存。
// 同步结果仍会更新普通缓存，供后续业务请求复用。
func (s *Service) cookieSyncForce(ctx context.Context, account, password string, cookies map[string]string, host, scheme, path string) map[string]string {
	return s.cookieSync(ctx, account, password, cookies, host, scheme, path, true)
}

func (s *Service) cookieSync(ctx context.Context, account, password string, cookies map[string]string, host, scheme, path string, force bool) map[string]string {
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
		synced := s.doCookieSync(ctx, account, password, cookies, host, scheme, path)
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
	synced := v.(map[string]string)
	maps.Copy(cookies, synced)
	return synced
}

// cachedCookieSync 读取未过期的 Cookie 同步缓存；过期条目惰性删除。
func (s *Service) cachedCookieSync(key string) map[string]string {
	s.syncMu.Lock()
	defer s.syncMu.Unlock()
	entry, ok := s.syncCache[key]
	if !ok {
		return nil
	}
	if time.Since(entry.at) >= s.syncTTL {
		delete(s.syncCache, key)
		return nil
	}
	return entry.cookies
}

// storeCookieSync 写入 Cookie 同步缓存。
func (s *Service) storeCookieSync(key string, synced map[string]string) {
	s.syncMu.Lock()
	defer s.syncMu.Unlock()
	s.syncCache[key] = syncCacheEntry{cookies: synced, at: time.Now()}
}

// doCookieSync 实际执行一次 Cookie 同步（不含缓存与并发合并）。
func (s *Service) doCookieSync(ctx context.Context, account, password string, cookies map[string]string, host, scheme, path string) map[string]string {
	if _, ok := cookies["wrdvpn_upstream_ip"]; !ok {
		cookies["wrdvpn_upstream_ip"] = client.VpnUpstreamIPDefault
	}
	s.vpnClient.TriggerSession(ctx, cookies, host, scheme)

	body, err := s.vpnClient.CookieSyncRequest(ctx, cookies, host, scheme, path)
	if err != nil {
		logger.SysLog(fmt.Sprintf("[VPN] Cookie 同步请求失败: %v", err))
		return nil
	}

	if vpncasParser.IsVpnLoginPage(body) {
		logger.SysLog("[VPN] CookieSync 检测到登录页，重新登录")
		if err := s.refreshCookies(ctx, account, password, cookies); err != nil {
			logger.SysLog(fmt.Sprintf("[VPN] 重新登录失败: %v", err))
			return nil
		}
		body, err = s.vpnClient.CookieSyncRequest(ctx, cookies, host, scheme, path)
		if err != nil || vpncasParser.IsVpnLoginPage(body) {
			return nil
		}
	}

	result := vpncasParser.ParseCookieSyncResponse(body)
	if len(result) > 0 {
		maps.Copy(cookies, result)
		_ = s.saveCookies(ctx, account, cookies)
	}
	return result
}

// cookieSyncCacheKey Cookie 同步缓存 key：账号 + 目标系统（host/scheme/path）。
func cookieSyncCacheKey(account, host, scheme, path string) string {
	return account + "|" + host + "|" + scheme + "|" + path
}

// ---------- 内部：代理请求（含重试） ----------

// proxyWithRelogin 执行代理请求，遇登录页自动重登后重试一次
func (s *Service) proxyWithRelogin(ctx context.Context, account, password string, cookies map[string]string, method, vpnURL string, formBody, headers map[string]string) ([]byte, error) {
	body, err := s.vpnClient.ProxyRequest(ctx, method, vpnURL, cookies, formBody, headers)
	if err != nil {
		return nil, err
	}
	if !vpncasParser.IsVpnLoginPage(body) {
		return body, nil
	}

	logger.SysLog("[VPN] 代理请求检测到登录页，重新登录")
	if err := s.refreshCookies(ctx, account, password, cookies); err != nil {
		return nil, fmt.Errorf("重新登录失败: %w", err)
	}
	body, err = s.vpnClient.ProxyRequest(ctx, method, vpnURL, cookies, formBody, headers)
	if err != nil {
		return nil, err
	}
	if vpncasParser.IsVpnLoginPage(body) {
		return nil, fmt.Errorf("智慧校园会话持续过期，请重新绑定")
	}
	return body, nil
}

// requestWithSync cookie 同步 + 代理请求（含过期自动重连）
func (s *Service) requestWithSync(ctx context.Context, account, password string, cookies map[string]string, info vpncasDomain.VpnSystemInfo, method, path string, queryParams, formBody, headers map[string]string) ([]byte, error) {
	if syncCookies := s.cookieSyncWithCookies(ctx, account, password, cookies, info.Host, info.Protocol, "/"); syncCookies != nil {
		maps.Copy(cookies, syncCookies)
	}
	vpnURL := buildVpnURL(info.Protocol, info.Hash, path, queryParams)
	return s.proxyWithRelogin(ctx, account, password, cookies, method, vpnURL, formBody, headers)
}

// ---------- 工具函数 ----------

func buildVpnURL(protocol, hash, path string, queryParams map[string]string) string {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	vpnURL := fmt.Sprintf("%s/%s/%s%s", client.VpnCasBaseURL, protocol, hash, path)
	if len(queryParams) > 0 {
		params := url.Values{}
		for k, v := range queryParams {
			params.Set(k, v)
		}
		vpnURL += "?" + params.Encode()
	}
	return vpnURL
}
