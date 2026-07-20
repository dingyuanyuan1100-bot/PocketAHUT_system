package application

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/domye/campus/client"
	"github.com/domye/campus/common"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/domye/campus/logger"
	"github.com/domye/campus/pkg/apperror"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
	logDB "github.com/domye/campus/storage/database/log"
)

// ---------- 会话管理 ----------

func (s *Service) loadCookies(ctx context.Context, sysUserAccount string) map[string]string {
	cred, err := s.sysCredRepo.Get(ctx, sysUserAccount, extSysUserCache.JwxtSysCode)
	if err != nil || cred == nil || cred.Token == "" {
		return nil
	}
	var cookies map[string]string
	if err := json.Unmarshal([]byte(cred.Token), &cookies); err == nil {
		return cookies
	}
	return map[string]string{"JSESSIONID": cred.Token}
}

func (s *Service) storeCookies(ctx context.Context, sysUserAccount string, cookies map[string]string) error {
	data, err := json.Marshal(cookies)
	if err != nil {
		return err
	}
	return s.sysCredRepo.Set(ctx, sysUserAccount, extSysUserCache.JwxtSysCode, string(data))
}

func (s *Service) updateSession(ctx context.Context, sysUserAccount, sessionID string) error {
	cookies := s.loadCookies(ctx, sysUserAccount)
	if cookies == nil {
		cookies = map[string]string{}
	}
	cookies["JSESSIONID"] = sessionID
	return s.storeCookies(ctx, sysUserAccount, cookies)
}

// ensureSession 确保用户有有效的 session，返回 sessionID 和完整 cookies
func (s *Service) ensureSession(ctx context.Context, sysUserAccount, password string, forceRelogin bool) (string, map[string]string, error) {
	v, err, _ := jwxtLoginSingle.Do("jwxt_login:"+sysUserAccount, func() (any, error) {
		cookies := s.loadCookies(ctx, sysUserAccount)
		if !forceRelogin && cookies != nil && cookies["JSESSIONID"] != "" {
			return cookies, nil
		}

		if delErr := s.sysCredRepo.Delete(ctx, sysUserAccount, extSysUserCache.JwxtSysCode); delErr != nil {
			common.SysError("清除过期凭证失败: " + delErr.Error())
		}

		newCookies, err := s.jwxtClient.JwxtLogin(ctx, sysUserAccount, password)
		if err != nil {
			logger.Push(logDB.LoginLog{
				UserID:     sysUserAccount,
				Username:   sysUserAccount,
				Type:       logDB.LoginTypeJwxt,
				Success:    0,
				FailReason: common.StringPtr(err.Error()),
			})
			return nil, err
		}

		logger.Push(logDB.LoginLog{
			UserID:   sysUserAccount,
			Username: sysUserAccount,
			Type:     logDB.LoginTypeJwxt,
			Success:  1,
		})

		if err := s.storeCookies(ctx, sysUserAccount, newCookies); err != nil {
			common.SysError("存储教务系统凭证失败: " + err.Error())
		}

		cookies = s.loadCookies(ctx, sysUserAccount)
		if cookies == nil || cookies["JSESSIONID"] == "" {
			return nil, apperror.NewAppError(apperror.ErrCodeInternal, "教务系统登录成功但是无法获取凭证")
		}
		return cookies, nil
	})
	if err != nil {
		return "", nil, err
	}
	cookies := v.(map[string]string)
	return cookies["JSESSIONID"], cookies, nil
}

// buildJwxtVPNURL 构建 jwxt 的 VPN 代理 URL（补充 /jsxsd 前缀 + 查询参数）
func buildJwxtVPNURL(path string, params map[string]string) string {
	info := vpncasDomain.VpnHashMapping["jwxt"]
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	if !strings.HasPrefix(path, "/jsxsd") {
		path = "/jsxsd" + path
	}
	u := fmt.Sprintf("%s/%s/%s%s", client.VpnCasBaseURL, info.Protocol, info.Hash, path)
	if len(params) > 0 {
		q := url.Values{}
		for k, v := range params {
			q.Set(k, v)
		}
		u += "?" + q.Encode()
	}
	return u
}

// mergeCookieMaps 合并多个 cookie map（后者覆盖前者）
func mergeCookieMaps(maps ...map[string]string) map[string]string {
	total := 0
	for _, m := range maps {
		total += len(m)
	}
	r := make(map[string]string, total)
	for _, m := range maps {
		for k, v := range m {
			r[k] = v
		}
	}
	return r
}

// jwxtLoginViaVPN 通过 VPN 代理完成教务系统登录，返回合并后的 cookies
func (s *Service) jwxtLoginViaVPN(ctx context.Context, sysUserAccount, password string) (map[string]string, error) {
	vpnUser, vpnPass, err := s.resolveVPNCreds(ctx, sysUserAccount)
	if err != nil {
		return nil, err
	}

	vpnClient := s.vpnCasService.Client()

	vpnCookies, err := s.vpnCasService.EnsureSession(ctx, vpnUser, vpnPass)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "VPN 登录失败", err)
	}

	preAuthCookies := s.vpnCasService.SyncCookies(ctx, vpnUser, vpnPass, vpnCookies, "jwxt.ahut.edu.cn", "http", "/")
	if preAuthCookies == nil || preAuthCookies["JSESSIONID"] == "" {
		return nil, apperror.NewAppError(apperror.ErrCodeUpstreamError, "VPN Cookie 同步失败")
	}

	// 通过 VPN 提交教务系统登录表单
	loginBody, err := vpnClient.ProxyRequest(ctx, "POST",
		buildJwxtVPNURL("/jsxsd/xk/LoginToXk", nil), vpnCookies,
		map[string]string{
			"userAccount": sysUserAccount, "userPassword": "",
			"encoded": client.BuildEncoded(sysUserAccount, password),
			"pwdstr1": "", "pwdstr2": "",
		}, nil)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "登录请求失败", err)
	}

	// VPN 会话过期时清除缓存后重试
	if client.IsVpnLoginPage(loginBody) {
		_ = s.sysCredRepo.Delete(ctx, vpnUser, extSysUserCache.VpnCasSysCode)
		if vpnCookies, err = s.vpnCasService.EnsureSession(ctx, vpnUser, vpnPass); err != nil {
			return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "VPN 重新登录失败", err)
		}
		loginBody, err = vpnClient.ProxyRequest(ctx, "POST",
			buildJwxtVPNURL("/jsxsd/xk/LoginToXk", nil), vpnCookies,
			map[string]string{
				"userAccount": sysUserAccount, "userPassword": "",
				"encoded": client.BuildEncoded(sysUserAccount, password),
				"pwdstr1": "", "pwdstr2": "",
			}, nil)
		if err != nil {
			return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "重试登录失败", err)
		}
	}

	// 验证登录结果
	bodyStr := string(loginBody)
	if strings.Contains(bodyStr, "<title>登录</title>") && !strings.Contains(bodyStr, "xsMain.jsp") {
		return nil, apperror.NewAppError(apperror.ErrCodeLoginFailed, "教务系统登录失败，请检查密码")
	}

	// 获取登录后的 session
	postAuthCookies := s.vpnCasService.SyncCookies(ctx, vpnUser, vpnPass, vpnCookies, "jwxt.ahut.edu.cn", "http", "/")

	return mergeCookieMaps(vpnCookies, preAuthCookies, postAuthCookies), nil
}

// jwxtRequestDirect 直连模式请求
func (s *Service) jwxtRequestDirect(ctx context.Context, userID, method, path string, params map[string]string) ([]byte, error) {
	sysUserAccount, password, err := s.resolveJwxtCreds(ctx, userID)
	if err != nil {
		return nil, err
	}

	sessionID, cookies, err := s.ensureSession(ctx, sysUserAccount, password, false)
	if err != nil {
		return nil, err
	}

	body, newSessionID, err := s.jwxtClient.DoRequest(ctx, cookies, method, path, params)
	if err != nil {
		return nil, err
	}

	maxRetries := 5
	for i := 0; i < maxRetries && clientIsSessionExpired(body); i++ {
		sessionID, cookies, err = s.ensureSession(ctx, sysUserAccount, password, true)
		if err != nil {
			return nil, err
		}
		body, newSessionID, err = s.jwxtClient.DoRequest(ctx, cookies, method, path, params)
		if err != nil {
			return nil, err
		}
	}

	if clientIsSessionExpired(body) {
		return nil, apperror.NewAppError(apperror.ErrCodeUnauthorized, "登录凭证异常，请重新绑定教务系统")
	}

	if newSessionID != "" && newSessionID != sessionID {
		if err := s.updateSession(ctx, sysUserAccount, newSessionID); err != nil {
			common.SysError("更新教务系统 session 失败: " + err.Error())
		}
	}

	return body, nil
}

// jwxtRequestDirectTimeout 直连模式请求（自定义超时），适用于上游响应较慢的场景。
func (s *Service) jwxtRequestDirectTimeout(ctx context.Context, userID, method, path string, params map[string]string, timeout time.Duration) ([]byte, error) {
	sysUserAccount, password, err := s.resolveJwxtCreds(ctx, userID)
	if err != nil {
		return nil, err
	}

	sessionID, cookies, err := s.ensureSession(ctx, sysUserAccount, password, false)
	if err != nil {
		return nil, err
	}

	body, newSessionID, err := s.jwxtClient.DoRequestTimeout(ctx, cookies, method, path, params, timeout)
	if err != nil {
		return nil, err
	}

	maxRetries := 5
	for i := 0; i < maxRetries && clientIsSessionExpired(body); i++ {
		sessionID, cookies, err = s.ensureSession(ctx, sysUserAccount, password, true)
		if err != nil {
			return nil, err
		}
		body, newSessionID, err = s.jwxtClient.DoRequestTimeout(ctx, cookies, method, path, params, timeout)
		if err != nil {
			return nil, err
		}
	}

	if clientIsSessionExpired(body) {
		return nil, apperror.NewAppError(apperror.ErrCodeUnauthorized, "登录凭证异常，请重新绑定教务系统")
	}

	if newSessionID != "" && newSessionID != sessionID {
		if err := s.updateSession(ctx, sysUserAccount, newSessionID); err != nil {
			common.SysError("更新教务系统 session 失败: " + err.Error())
		}
	}

	return body, nil
}

// jwxtRequestViaVPN 通过 VPN 代理请求教务系统
// 使用 EnsureSession + 直接 ProxyRequest，跳过每次请求的 cookie 同步以降低延迟、避免高并发阻塞
func (s *Service) jwxtRequestViaVPN(ctx context.Context, userID, method, path string, params map[string]string) ([]byte, error) {
	sysUserAccount, password, err := s.resolveJwxtCreds(ctx, userID)
	if err != nil {
		return nil, err
	}
	vpnUser, vpnPass, err := s.resolveVPNCreds(ctx, sysUserAccount)
	if err != nil {
		return nil, err
	}

	vpnClient := s.vpnCasService.Client()

	for i := 0; i < 5; i++ {
		// singleflight 保护的 VPN 会话确保（不包含 cookie 同步）
		vpnCookies, err := s.vpnCasService.EnsureSession(ctx, vpnUser, vpnPass)
		if err != nil {
			return nil, err
		}

		vpnURL := buildJwxtVPNURL(path, params)
		body, err := vpnClient.ProxyRequest(ctx, method, vpnURL, vpnCookies, nil, nil)
		if err != nil {
			return nil, err
		}

		// VPN 登录页 → 会话过期，清除后重试
		if client.IsVpnLoginPage(body) {
			_ = s.sysCredRepo.Delete(ctx, vpnUser, extSysUserCache.VpnCasSysCode)
			continue
		}

		if !clientIsSessionExpired(body) {
			return body, nil
		}

		// jwxt session 过期，通过 VPN 重新登录教务系统
		if _, err := s.jwxtLoginViaVPN(ctx, sysUserAccount, password); err != nil {
			return nil, err
		}
	}
	return nil, apperror.NewAppError(apperror.ErrCodeUnauthorized, "登录凭证异常，请重新绑定教务系统")
}

// jwxtRequestViaVPNTimeout 通过 VPN 代理请求教务系统（自定义超时），适用于上游响应较慢的场景。
func (s *Service) jwxtRequestViaVPNTimeout(ctx context.Context, userID, method, path string, params map[string]string, timeout time.Duration) ([]byte, error) {
	sysUserAccount, password, err := s.resolveJwxtCreds(ctx, userID)
	if err != nil {
		return nil, err
	}
	vpnUser, vpnPass, err := s.resolveVPNCreds(ctx, sysUserAccount)
	if err != nil {
		return nil, err
	}

	vpnClient := s.vpnCasService.Client()

	for i := 0; i < 5; i++ {
		vpnCookies, err := s.vpnCasService.EnsureSession(ctx, vpnUser, vpnPass)
		if err != nil {
			return nil, err
		}

		vpnURL := buildJwxtVPNURL(path, params)
		body, err := vpnClient.ProxyRequestTimeout(ctx, method, vpnURL, vpnCookies, nil, nil, timeout)
		if err != nil {
			return nil, err
		}

		if client.IsVpnLoginPage(body) {
			_ = s.sysCredRepo.Delete(ctx, vpnUser, extSysUserCache.VpnCasSysCode)
			continue
		}

		if !clientIsSessionExpired(body) {
			return body, nil
		}

		if _, err := s.jwxtLoginViaVPN(ctx, sysUserAccount, password); err != nil {
			return nil, err
		}
	}
	return nil, apperror.NewAppError(apperror.ErrCodeUnauthorized, "登录凭证异常，请重新绑定教务系统")
}

// clientIsSessionExpired 检查 jwxt 响应是否表示 session 过期
func clientIsSessionExpired(body []byte) bool {
	s := string(body)
	return strings.Contains(s, "<title>登录</title>") ||
		strings.Contains(s, "LoginToXk") ||
		strings.Contains(s, "请先登录系统")
}
