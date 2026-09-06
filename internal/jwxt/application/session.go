package application

import (
	"context"
	"time"

	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/shared"
	jwxtDomain "github.com/domye/campus/internal/jwxt/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/logger"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
)

// ---------- 会话管理（直连模式） ----------

// updateSession 更新 cookies 中的 JSESSIONID 并持久化。
// userID 为后端缓存 key（与其余 sys_cred 一致），cookies 由调用方传入避免重复 Redis 读取。
func (s *Service) updateSession(ctx context.Context, userID, sessionID string, cookies map[string]string) error {
	if cookies == nil {
		cookies = map[string]string{}
	}
	cookies["JSESSIONID"] = sessionID
	return s.credMgr.Save(ctx, userID, &client.CachedCredential{Cookies: cookies})
}

// loginWithLog 教务系统登录并记录登录日志，返回凭证。
func (s *Service) loginWithLog(ctx context.Context, sysUserAccount, password string) (*client.CachedCredential, error) {
	newCookies, err := s.jwxtClient.JwxtLogin(ctx, sysUserAccount, password)
	if err != nil {
		s.recorder.RecordLogin(&shared.LoginParams{
			UserID:     sysUserAccount,
			Username:   sysUserAccount,
			LoginType:  shared.LoginTypeJwxt,
			Success:    0,
			FailReason: err.Error(),
		})
		return nil, err
	}

	s.recorder.RecordLogin(&shared.LoginParams{
		UserID:    sysUserAccount,
		Username:  sysUserAccount,
		LoginType: shared.LoginTypeJwxt,
		Success:   1,
	})

	if newCookies["JSESSIONID"] == "" {
		return nil, apperror.NewAppError(apperror.ErrCodeInternal, "教务系统登录成功但是无法获取凭证")
	}
	return &client.CachedCredential{Cookies: newCookies}, nil
}

// ensureSession 确保用户有有效的 session，返回 sessionID 和完整 cookies。
// userID 为后端缓存 key；sysUserAccount/password 仅用于上游登录。支持并发调用（CredentialManager 合并同用户登录）。
func (s *Service) ensureSession(ctx context.Context, userID, sysUserAccount, password string, forceRelogin bool) (string, map[string]string, error) {
	loginFn := func(ctx context.Context) (*client.CachedCredential, error) {
		return s.loginWithLog(ctx, sysUserAccount, password)
	}
	cred, err := s.credMgr.Ensure(ctx, userID, forceRelogin, loginFn)
	if err != nil {
		return "", nil, err
	}
	if !forceRelogin && cred.Cookies["JSESSIONID"] == "" {
		// 缓存无有效 JSESSIONID（历史脏数据）：强制重登一次，避免请求必失败。
		cred, err = s.credMgr.Ensure(ctx, userID, true, loginFn)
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
	sysUserAccount, password, err := credential.ResolveSysUserCreds(sysUser)
	if err != nil {
		return nil, err
	}
	var doFn doDirectFn = func(cookies map[string]string) ([]byte, string, error) {
		return s.jwxtClient.DoRequest(ctx, cookies, method, path, params)
	}
	return s.jwxtDirectWithRetry(ctx, sysUser.UserID, sysUserAccount, password, doFn)
}

// doDirectFn 执行一次直连请求，返回 body、新 sessionID 和错误。
type doDirectFn func(cookies map[string]string) ([]byte, string, error)

// jwxtDirectWithRetry 直连请求通用重试逻辑：session 确保 → 请求 → session 过期重试
func (s *Service) jwxtDirectWithRetry(ctx context.Context, userID, sysUserAccount, password string, doFn doDirectFn) ([]byte, error) {
	policy := client.SessionRetryPolicy{MaxAttempts: 6, Backoff: 200 * time.Millisecond}
	var currentSessionID string
	var currentCookies map[string]string

	result, err := client.RetryWithSession(ctx, policy,
		func(ctx context.Context, force bool) (map[string]string, error) {
			sid, cookies, err := s.ensureSession(ctx, userID, sysUserAccount, password, force)
			if err != nil {
				return nil, err
			}
			currentSessionID, currentCookies = sid, cookies
			return cookies, nil
		},
		func(ctx context.Context, cookies map[string]string) (client.SessionResult, error) {
			body, newSessionID, err := doFn(cookies)
			return client.SessionResult{Body: body, SessionID: newSessionID}, err
		},
		func(r client.SessionResult) bool { return jwxtDomain.IsJwxtSessionExpired(r.Body) },
		apperror.SessionExhausted(),
	)
	if err != nil {
		return nil, err
	}

	if result.SessionID != "" && result.SessionID != currentSessionID {
		// cookies 已在内存中，传入避免重复 Redis 读取
		if err := s.updateSession(ctx, userID, result.SessionID, currentCookies); err != nil {
			logger.SysError("更新教务系统 session 失败: " + err.Error())
		}
	}

	return result.Body, nil
}

// jwxtRequestViaVPN forceVpn 模式通过 VPN 代理请求教务系统（仅 VPN 绑定，SSO 自动登录）。
func (s *Service) jwxtRequestViaVPN(ctx context.Context, userID, method, path string, params map[string]string) ([]byte, error) {
	vpnUser, vpnPass, err := s.credResolver.ResolveByUserID(ctx, userID, extSysUserCache.VpnCasSysCode, "智慧校园未绑定")
	if err != nil {
		return nil, err
	}
	// ponytail: forceVpn 模式下 jwxt 凭证 = VPN 凭证
	return s.jwxtProxy(ctx, jwxtDomain.JwxtProxyRequest{
		UserID: userID, VpnUser: vpnUser, VpnPass: vpnPass,
		Method: method, Path: path, Params: params,
		LoginAccount: vpnUser, LoginPassword: vpnPass,
	})
}

// jwxtRequestViaVPNWithUser 通过 VPN 代理请求教务系统（复用已解析的 jwxt 绑定，避免重复查询）。
func (s *Service) jwxtRequestViaVPNWithUser(ctx context.Context, sysUser *extSysUserDB.SysUser, method, path string, params map[string]string) ([]byte, error) {
	sysUserAccount, password, err := credential.ResolveSysUserCreds(sysUser)
	if err != nil {
		return nil, err
	}
	vpnUser, vpnPass, err := s.credResolver.ResolveByUsername(ctx, sysUserAccount, extSysUserCache.VpnCasSysCode, "智慧校园未绑定")
	if err != nil {
		return nil, err
	}
	return s.jwxtProxy(ctx, jwxtDomain.JwxtProxyRequest{
		UserID: sysUser.UserID, VpnUser: vpnUser, VpnPass: vpnPass,
		Method: method, Path: path, Params: params,
		LoginAccount: sysUserAccount, LoginPassword: password,
	})
}

// jwxtProxy 通过 jwxt adapter 发起业务请求（URL 构建、session 过期判定、重登编排均在 adapter 内）。
func (s *Service) jwxtProxy(ctx context.Context, req jwxtDomain.JwxtProxyRequest) ([]byte, error) {
	if s.vpnAdapter == nil {
		return nil, apperror.NewAppError(apperror.ErrCodeInternal, "智慧校园服务未初始化")
	}
	return s.vpnAdapter.JwxtRequest(ctx, req)
}
