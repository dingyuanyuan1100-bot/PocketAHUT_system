package application

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/domye/campus/internal/client"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/backoff"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/pkg/strutil"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	logDB "github.com/domye/campus/storage/database/log"
)

// ---------- 会话管理（直连模式） ----------

// updateSession 更新 cookies 中的 JSESSIONID 并持久化。
// cookies 由调用方传入，避免重复 Redis 读取。
func (s *Service) updateSession(ctx context.Context, sysUserAccount, sessionID string, cookies map[string]string) error {
	if cookies == nil {
		cookies = map[string]string{}
	}
	cookies["JSESSIONID"] = sessionID
	return s.credMgr.Save(ctx, sysUserAccount, &client.CachedCredential{Cookies: cookies})
}

// loginWithLog 教务系统登录并记录登录日志，返回凭证。
func (s *Service) loginWithLog(ctx context.Context, sysUserAccount, password string) (*client.CachedCredential, error) {
	newCookies, err := s.jwxtClient.JwxtLogin(ctx, sysUserAccount, password)
	if err != nil {
		logger.Push(logger.LoginLogEntry{
			UserID:     sysUserAccount,
			Username:   sysUserAccount,
			Type:       logDB.LoginTypeJwxt,
			Success:    0,
			FailReason: strutil.StringPtr(err.Error()),
		})
		return nil, err
	}

	logger.Push(logger.LoginLogEntry{
		UserID:   sysUserAccount,
		Username: sysUserAccount,
		Type:     logDB.LoginTypeJwxt,
		Success:  1,
	})

	if newCookies["JSESSIONID"] == "" {
		return nil, apperror.NewAppError(apperror.ErrCodeInternal, "教务系统登录成功但是无法获取凭证")
	}
	return &client.CachedCredential{Cookies: newCookies}, nil
}

// ensureSession 确保用户有有效的 session，返回 sessionID 和完整 cookies。
// 支持并发调用：内部通过 CredentialManager 合并同用户登录。
func (s *Service) ensureSession(ctx context.Context, sysUserAccount, password string, forceRelogin bool) (string, map[string]string, error) {
	loginFn := func(ctx context.Context) (*client.CachedCredential, error) {
		return s.loginWithLog(ctx, sysUserAccount, password)
	}
	cred, err := s.credMgr.Ensure(ctx, sysUserAccount, forceRelogin, loginFn)
	if err != nil {
		return "", nil, err
	}
	if !forceRelogin && cred.Cookies["JSESSIONID"] == "" {
		// 缓存无有效 JSESSIONID（历史脏数据）：强制重登一次，避免请求必失败。
		cred, err = s.credMgr.Ensure(ctx, sysUserAccount, true, loginFn)
		if err != nil {
			return "", nil, err
		}
	}
	cookies := cred.Cookies
	return cookies["JSESSIONID"], cookies, nil
}

// ---------- 请求入口 ----------

// jwxtRequestDirectWithUser 直连模式请求（复用已解析的 jwxt 绑定，避免重复查询）。
func (s *Service) jwxtRequestDirectWithUser(ctx context.Context, sysUser *extSysUserDB.SysUser, method, path string, params map[string]string) ([]byte, error) {
	sysUserAccount, password, err := decryptJwxtCreds(sysUser)
	if err != nil {
		return nil, err
	}
	var doFn doDirectFn = func(cookies map[string]string) ([]byte, string, error) {
		return s.jwxtClient.DoRequest(ctx, cookies, method, path, params)
	}
	return s.jwxtDirectWithRetry(ctx, sysUserAccount, password, doFn)
}

// doDirectFn 执行一次直连请求，返回 body、新 sessionID 和错误。
type doDirectFn func(cookies map[string]string) ([]byte, string, error)

// jwxtDirectWithRetry 直连请求通用重试逻辑：session 确保 → 请求 → session 过期重试
func (s *Service) jwxtDirectWithRetry(ctx context.Context, sysUserAccount, password string, doFn doDirectFn) ([]byte, error) {
	currentSessionID, cookies, err := s.ensureSession(ctx, sysUserAccount, password, false)
	if err != nil {
		return nil, err
	}

	body, newSessionID, err := doFn(cookies)
	if err != nil {
		return nil, err
	}

	for i := 0; i < 5 && vpncasApp.IsJwxtSessionExpired(body); i++ {
		// 指数退避: 200ms → 400ms → 800ms → 1.6s → 3.2s，减轻上游压力
		time.Sleep(backoff.ExponentialBackoff(200*time.Millisecond, i))
		currentSessionID, cookies, err = s.ensureSession(ctx, sysUserAccount, password, true)
		if err != nil {
			return nil, err
		}
		body, newSessionID, err = doFn(cookies)
		if err != nil {
			return nil, err
		}
	}

	if vpncasApp.IsJwxtSessionExpired(body) {
		return nil, apperror.NewAppError(apperror.ErrCodeUnauthorized, "登录凭证异常，请重新绑定教务系统")
	}

	if newSessionID != "" && newSessionID != currentSessionID {
		// cookies 已在内存中，传入避免重复 Redis 读取
		if err := s.updateSession(ctx, sysUserAccount, newSessionID, cookies); err != nil {
			logger.SysError("更新教务系统 session 失败: " + err.Error())
		}
	}

	return body, nil
}

// jwxtRequestViaVPN forceVpn 模式通过 VPN 代理请求教务系统（仅 VPN 绑定，SSO 自动登录）。
func (s *Service) jwxtRequestViaVPN(ctx context.Context, userID, method, path string, params map[string]string) ([]byte, error) {
	vpnMgr, err := s.requireVpnManager()
	if err != nil {
		return nil, err
	}

	vpnUser, vpnPass, err := s.resolveVpnByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	vpnURL, err := s.buildJwxtVPNURL(path, params)
	if err != nil {
		return nil, err
	}

	return vpnMgr.Proxy(ctx, vpncasApp.VpnProxyRequest{
		VpnUser:       vpnUser,
		VpnPass:       vpnPass,
		Method:        method,
		URL:           vpnURL,
		LoginAccount:  vpnUser,
		LoginPassword: vpnPass,
		IsExpired:     vpncasApp.IsJwxtSessionExpired,
	})
}

// jwxtRequestViaVPNWithUser 通过 VPN 代理请求教务系统（复用已解析的 jwxt 绑定，避免重复查询）。
func (s *Service) jwxtRequestViaVPNWithUser(ctx context.Context, sysUser *extSysUserDB.SysUser, method, path string, params map[string]string) ([]byte, error) {
	vpnMgr, err := s.requireVpnManager()
	if err != nil {
		return nil, err
	}

	sysUserAccount, password, err := decryptJwxtCreds(sysUser)
	if err != nil {
		return nil, err
	}
	vpnUser, vpnPass, err := s.resolveVPNCreds(ctx, sysUserAccount)
	if err != nil {
		return nil, err
	}

	vpnURL, err := s.buildJwxtVPNURL(path, params)
	if err != nil {
		return nil, err
	}

	return vpnMgr.Proxy(ctx, vpncasApp.VpnProxyRequest{
		VpnUser:       vpnUser,
		VpnPass:       vpnPass,
		Method:        method,
		URL:           vpnURL,
		LoginAccount:  sysUserAccount,
		LoginPassword: password,
		IsExpired:     vpncasApp.IsJwxtSessionExpired,
	})
}

// requireVpnManager 返回 VPN 会话管理接口；vpnCasService 为 nil 时报错
func (s *Service) requireVpnManager() (vpncasApp.VpnSessionManager, error) {
	if s.vpnCasService == nil {
		return nil, apperror.NewAppError(apperror.ErrCodeInternal, "智慧校园服务未初始化")
	}
	return s.vpnCasService, nil
}

// buildJwxtVPNURL 构建 jwxt 的 VPN 代理 URL（补充 /jsxsd 前缀 + 查询参数）
func (s *Service) buildJwxtVPNURL(path string, params map[string]string) (string, error) {
	info, ok := vpncasDomain.VpnHashMapping["jwxt"]
	if !ok {
		return "", fmt.Errorf("未知的系统标识: jwxt")
	}
	u := vpncasDomain.BuildVpnURL(info.Host, "/jsxsd"+ensureLeadingSlash(path), info.Protocol)
	if len(params) > 0 {
		q := url.Values{}
		for k, v := range params {
			q.Set(k, v)
		}
		u += "?" + q.Encode()
	}
	return u, nil
}

func ensureLeadingSlash(path string) string {
	if len(path) == 0 || path[0] != '/' {
		return "/" + path
	}
	return path
}
