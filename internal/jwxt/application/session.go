package application

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/domye/campus/internal/client"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/pkg/strutil"
	logDB "github.com/domye/campus/storage/database/log"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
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

// updateSession 更新 cookies 中的 JSESSIONID 并持久化。
// cookies 由调用方传入，避免重复 Redis 读取。
func (s *Service) updateSession(ctx context.Context, sysUserAccount, sessionID string, cookies map[string]string) error {
	if cookies == nil {
		cookies = map[string]string{}
	}
	cookies["JSESSIONID"] = sessionID
	return s.storeCookies(ctx, sysUserAccount, cookies)
}

// ensureSession 确保用户有有效的 session，返回 sessionID 和完整 cookies
func (s *Service) ensureSession(ctx context.Context, sysUserAccount, password string, forceRelogin bool) (string, map[string]string, error) {
	key := "jwxt_login:" + sysUserAccount
	if forceRelogin {
		key = "jwxt_relogin:" + sysUserAccount
	}
	v, err, _ := s.jwxtLoginSingle.Do(key, func() (any, error) {
		cookies := s.loadCookies(ctx, sysUserAccount)
		if !forceRelogin && cookies != nil && cookies["JSESSIONID"] != "" {
			return cookies, nil
		}

		if delErr := s.sysCredRepo.Delete(ctx, sysUserAccount, extSysUserCache.JwxtSysCode); delErr != nil {
			logger.SysError("清除过期凭证失败: " + delErr.Error())
		}

		newCookies, err := s.jwxtClient.JwxtLogin(ctx, sysUserAccount, password)
		if err != nil {
			logger.Push(logDB.LoginLog{
				UserID:     sysUserAccount,
				Username:   sysUserAccount,
				Type:       logDB.LoginTypeJwxt,
				Success:    0,
				FailReason: strutil.StringPtr(err.Error()),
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
			logger.SysError("存储教务系统凭证失败: " + err.Error())
		}

		if newCookies["JSESSIONID"] == "" {
			return nil, apperror.NewAppError(apperror.ErrCodeInternal, "教务系统登录成功但是无法获取凭证")
		}
		return newCookies, nil
	})
	if err != nil {
		return "", nil, err
	}
	cookies := v.(map[string]string)
	return cookies["JSESSIONID"], cookies, nil
}

// buildJwxtVPNURL 构建 jwxt 的 VPN 代理 URL（补充 /jsxsd 前缀 + 查询参数）
func buildJwxtVPNURL(path string, params map[string]string) string {
	info, ok := vpncasDomain.VpnHashMapping["jwxt"]
	if !ok {
		return ""
	}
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
	// preAuthCookies 是 best-effort: VPN 重新登录后上游 jar 为空，无 JSESSIONID 属于正常
	// JSESSIONID 会通过登录 POST 后的 postAuthCookies 获取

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
	return s.jwxtDirectWithRetry(ctx, userID, method, path, params,
		func(cookies map[string]string) ([]byte, string, error) {
			return s.jwxtClient.DoRequest(ctx, cookies, method, path, params)
		})
}

// jwxtRequestDirectTimeout 直连模式请求（自定义超时），适用于上游响应较慢的场景。
func (s *Service) jwxtRequestDirectTimeout(ctx context.Context, userID, method, path string, params map[string]string, timeout time.Duration) ([]byte, error) {
	return s.jwxtDirectWithRetry(ctx, userID, method, path, params,
		func(cookies map[string]string) ([]byte, string, error) {
			return s.jwxtClient.DoRequestTimeout(ctx, cookies, method, path, params, timeout)
		})
}

// doDirectFn 执行一次直连请求，返回 body、新 sessionID 和错误。
type doDirectFn func(cookies map[string]string) ([]byte, string, error)

// jwxtDirectWithRetry 直连请求通用重试逻辑：凭证解析 → session 确保 → 请求 → session 过期重试
func (s *Service) jwxtDirectWithRetry(ctx context.Context, userID, method, path string, params map[string]string, doFn doDirectFn) ([]byte, error) {
	sysUserAccount, password, err := s.resolveJwxtCreds(ctx, userID)
	if err != nil {
		return nil, err
	}

	currentSessionID, cookies, err := s.ensureSession(ctx, sysUserAccount, password, false)
	if err != nil {
		return nil, err
	}

	body, newSessionID, err := doFn(cookies)
	if err != nil {
		return nil, err
	}

	for i := 0; i < 5 && clientIsSessionExpired(body); i++ {
		// 指数退避: 200ms → 400ms → 800ms → 1.6s → 3.2s，减轻上游压力
		time.Sleep(time.Duration(200<<i) * time.Millisecond)
		currentSessionID, cookies, err = s.ensureSession(ctx, sysUserAccount, password, true)
		if err != nil {
			return nil, err
		}
		body, newSessionID, err = doFn(cookies)
		if err != nil {
			return nil, err
		}
	}

	if clientIsSessionExpired(body) {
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

// jwxtRequestViaVPN 通过 VPN 代理请求教务系统
// 使用 EnsureSession + 直接 ProxyRequest，跳过每次请求的 cookie 同步以降低延迟、避免高并发阻塞
func (s *Service) jwxtRequestViaVPN(ctx context.Context, userID, method, path string, params map[string]string) ([]byte, error) {
	return s.jwxtVPNWithRetry(ctx, userID, method, path, params,
		func(vpnCookies map[string]string) ([]byte, error) {
			vpnURL := buildJwxtVPNURL(path, params)
			return s.vpnCasService.Client().ProxyRequest(ctx, method, vpnURL, vpnCookies, nil, nil)
		})
}

// jwxtRequestViaVPNTimeout 通过 VPN 代理请求教务系统（自定义超时），适用于上游响应较慢的场景。
func (s *Service) jwxtRequestViaVPNTimeout(ctx context.Context, userID, method, path string, params map[string]string, timeout time.Duration) ([]byte, error) {
	return s.jwxtVPNWithRetry(ctx, userID, method, path, params,
		func(vpnCookies map[string]string) ([]byte, error) {
			vpnURL := buildJwxtVPNURL(path, params)
			return s.vpnCasService.Client().ProxyRequestTimeout(ctx, method, vpnURL, vpnCookies, nil, nil, timeout)
		})
}

// doVPNFn 执行一次 VPN 代理请求，返回 body 和错误。
type doVPNFn func(vpnCookies map[string]string) ([]byte, error)

// jwxtVPNWithRetry VPN 代理请求通用重试逻辑：凭证解析 → VPN 会话确保 → 请求 → VPN/jwxt 过期重试
func (s *Service) jwxtVPNWithRetry(ctx context.Context, userID, method, path string, params map[string]string, doFn doVPNFn) ([]byte, error) {
	sysUserAccount, password, err := s.resolveJwxtCreds(ctx, userID)
	if err != nil {
		return nil, err
	}
	vpnUser, vpnPass, err := s.resolveVPNCreds(ctx, sysUserAccount)
	if err != nil {
		return nil, err
	}

	for i := 0; i < 5; i++ {
		// 指数退避: 200ms → 400ms → 800ms → 1.6s → 3.2s，减轻上游压力
		time.Sleep(time.Duration(200<<i) * time.Millisecond)
		vpnCookies, err := s.vpnCasService.EnsureSession(ctx, vpnUser, vpnPass)
		if err != nil {
			return nil, err
		}

		body, err := doFn(vpnCookies)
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
	return bytes.Contains(body, []byte("<title>登录</title>")) ||
		bytes.Contains(body, []byte("LoginToXk")) ||
		bytes.Contains(body, []byte("请先登录系统"))
}
