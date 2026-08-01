package application

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"time"

	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/pkg/strutil"
	logDB "github.com/domye/campus/storage/database/log"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
)

// ---------- 会话管理（直连模式） ----------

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

// ---------- 请求入口 ----------

// jwxtRequestDirect 直连模式请求
func (s *Service) jwxtRequestDirect(ctx context.Context, userID, method, path string, params map[string]string) ([]byte, error) {
	return s.jwxtDirectWithRetry(ctx, userID, method, path, params,
		func(cookies map[string]string) ([]byte, string, error) {
			return s.jwxtClient.DoRequest(ctx, cookies, method, path, params)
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
// 凭证解析在 jwxt（业务领域），重试编排与 SSO/表单登录下沉到 vpncas 包
func (s *Service) jwxtRequestViaVPN(ctx context.Context, userID, method, path string, params map[string]string) ([]byte, error) {
	vpnMgr, err := s.requireVpnManager()
	if err != nil {
		return nil, err
	}

	var (
		sysUserAccount, password string
		vpnUser, vpnPass          string
	)

	if s.forceVpn {
		// forceVpn：仅 VPN 绑定，SSO 自动登录，无需 jwxt 绑定查询
		vpnUser, vpnPass, err = s.resolveVpnByUserID(ctx, userID)
		if err != nil {
			return nil, err
		}
		sysUserAccount = vpnUser
	} else {
		sysUserAccount, password, err = s.resolveJwxtCreds(ctx, userID)
		if err != nil {
			return nil, err
		}
		vpnUser, vpnPass, err = s.resolveVPNCreds(ctx, sysUserAccount)
		if err != nil {
			return nil, err
		}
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
		return nil, apperror.NewAppError(apperror.ErrCodeInternal, "VPN 服务未初始化")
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

// clientIsSessionExpired 检查 jwxt 响应是否表示 session 过期（直连模式）
func clientIsSessionExpired(body []byte) bool {
	return contains(body, "<title>登录</title>") ||
		contains(body, "LoginToXk") ||
		contains(body, "请先登录系统")
}

func contains(body []byte, sub string) bool {
	if len(sub) == 0 {
		return true
	}
	for i := 0; i+len(sub) <= len(body); i++ {
		if string(body[i:i+len(sub)]) == sub {
			return true
		}
	}
	return false
}
