package application

import (
	"context"
	"time"

	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/credential"
	jwxtDomain "github.com/domye/campus/internal/jwxt/domain"
	"github.com/domye/campus/internal/shared"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/pkg/session"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
)

// ---------- 会话管理（直连模式） ----------

// updateSession 更新 cookies 中的 JSESSIONID 并持久化。
// userID 为后端缓存 key（与其余 sys_cred 一致），cookies 由调用方传入避免重复 Redis 读取。
func (s *Service) updateSession(ctx context.Context, userID, sessionID string, cookies map[string]string) error {
	if cookies == nil {
		cookies = map[string]string{}
	}
	cookies[client.JwxtCookieSession] = sessionID
	return s.sys.SaveCookies(ctx, userID, cookies)
}

// loginJwxtWithLog 教务系统登录并记录登录日志，返回凭证。
func loginJwxtWithLog(ctx context.Context, gateway JwxtGateway, recorder shared.Recorder, sysUserAccount, password string) (*session.CachedCredential, error) {
	newCookies, err := gateway.JwxtLogin(ctx, sysUserAccount, password)
	shared.RecordLoginResult(recorder, shared.LoginParams{
		UserID:    sysUserAccount,
		Username:  sysUserAccount,
		LoginType: shared.LoginTypeJwxt,
	}, err)
	if err != nil {
		return nil, err
	}

	if newCookies[client.JwxtCookieSession] == "" {
		return nil, apperror.NewAppError(apperror.ErrCodeInternal, "教务系统登录成功但是无法获取凭证")
	}
	return &session.CachedCredential{Cookies: newCookies}, nil
}

// hasJwxtSession 判断缓存凭证是否含教务会话字段（历史脏数据可能只有 SERVERID）。
func hasJwxtSession(cred *session.CachedCredential) bool {
	return cred.Cookies[client.JwxtCookieSession] != ""
}

// ensureSession 确保用户有有效的 session，返回 sessionID 和完整 cookies。
// userID 为后端缓存 key；binding 为调用方已取得并用于路由决策的绑定行，
// 以其作为 authority 证明可避免缓存命中路径上重复查库。
func (s *Service) ensureSession(ctx context.Context, userID string, binding *extSysUserDB.SysUser, forceRelogin bool) (string, map[string]string, error) {
	cred, err := s.sys.EnsureFor(ctx, userID, credential.EnsureOptions{
		Force:   forceRelogin,
		Binding: binding,
		Valid:   hasJwxtSession,
	})
	if err != nil {
		return "", nil, err
	}
	return cred.Cookies[client.JwxtCookieSession], cred.Cookies, nil
}

// ---------- 请求入口 ----------

// jwxtRequestDirectWithUser 直连模式请求（复用已校验的 jwxt 绑定行，避免重复查询）。
func (s *Service) jwxtRequestDirectWithUser(ctx context.Context, sysUser *extSysUserDB.SysUser, method, path string, params map[string]string) ([]byte, error) {
	var doFn doDirectFn = func(cookies map[string]string) ([]byte, string, error) {
		return s.jwxtClient.DoRequest(ctx, cookies, method, path, params)
	}
	return s.jwxtDirectWithRetry(ctx, sysUser, doFn)
}

// doDirectFn 执行一次直连请求，返回 body、新 sessionID 和错误。
type doDirectFn func(cookies map[string]string) ([]byte, string, error)

// jwxtDirectWithRetry 直连请求通用重试逻辑：session 确保 → 请求 → session 过期重试
func (s *Service) jwxtDirectWithRetry(ctx context.Context, sysUser *extSysUserDB.SysUser, doFn doDirectFn) ([]byte, error) {
	policy := session.SessionRetryPolicy{MaxAttempts: 6, Backoff: 200 * time.Millisecond}
	var currentSessionID string
	var currentCookies map[string]string

	result, err := session.RetryWithSession(ctx, policy,
		func(ctx context.Context, force bool) (map[string]string, error) {
			sid, cookies, err := s.ensureSession(ctx, sysUser.UserID, sysUser, force)
			if err != nil {
				return nil, err
			}
			currentSessionID, currentCookies = sid, cookies
			return cookies, nil
		},
		func(ctx context.Context, cookies map[string]string) (session.SessionResult, error) {
			body, newSessionID, err := doFn(cookies)
			return session.SessionResult{Body: body, SessionID: newSessionID}, err
		},
		func(r session.SessionResult) bool { return jwxtDomain.IsJwxtSessionExpired(r.Body) },
		apperror.SessionExhausted(),
	)
	if err != nil {
		return nil, err
	}

	if result.SessionID != "" && result.SessionID != currentSessionID {
		// cookies 已在内存中，传入避免重复 Redis 读取
		if err := s.updateSession(ctx, sysUser.UserID, result.SessionID, currentCookies); err != nil {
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
