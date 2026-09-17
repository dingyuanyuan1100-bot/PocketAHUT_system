package application

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"strings"

	"github.com/domye/campus/internal/client"
	jwxtDomain "github.com/domye/campus/internal/jwxt/domain"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/internal/vpncas/cas"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/logger"
)

// JwxtAdapter 教务系统 VPN 适配器。
// 封装 jwxt 特有的 SSO/表单登录与业务请求编排，VPN Core 不含教务系统语义。
type JwxtAdapter struct {
	vpn vpncasApp.VpnSessionManager
}

// NewJwxtAdapter 创建教务系统 VPN 适配器。
func NewJwxtAdapter(vpn vpncasApp.VpnSessionManager) *JwxtAdapter {
	return &JwxtAdapter{vpn: vpn}
}

// JwxtRequest 通过 VPN 代理请求 jwxt 业务接口，session 过期自动 SSO/表单重登。
func (a *JwxtAdapter) JwxtRequest(ctx context.Context, req jwxtDomain.JwxtProxyRequest) ([]byte, error) {
	vpnURL := vpncasDomain.BuildJwxtURL(req.Path, req.Params)
	return a.vpn.Proxy(ctx, vpncasApp.VpnProxyRequest{
		UserID:    req.UserID,
		VpnUser:   req.VpnUser,
		VpnPass:   req.VpnPass,
		Method:    req.Method,
		URL:       vpnURL,
		IsExpired: jwxtDomain.IsJwxtSessionExpired,
		ReLogin: func(ctx context.Context) (map[string]string, error) {
			return a.LoginVPN(ctx, req.UserID, req.LoginAccount, req.LoginPassword, req.VpnUser, req.VpnPass)
		},
	})
}

// LoginVPN 完成 VPN 侧登录（SSO 优先，表单回退），返回合并 cookies。
// password 为空时仅走 SSO，失败不回退表单。
func (a *JwxtAdapter) LoginVPN(ctx context.Context, userID, sysUserAccount, password, vpnUser, vpnPass string) (map[string]string, error) {
	vpnCookies, err := a.vpn.EnsureSession(ctx, userID, vpnUser, vpnPass)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "智慧校园登录失败", err)
	}

	// 优先走 SSO 自动登录（cas.ahut.edu.cn），免 jwxt 密码
	ssoCookies, ssoErr := a.loginViaSSO(ctx, userID, vpnUser, vpnPass, vpnCookies)
	if ssoErr == nil {
		return ssoCookies, nil
	}
	logger.SysLog(fmt.Sprintf("[VPN] SSO 自动登录失败: %v", ssoErr))

	// 无 jwxt 密码（forceVpn 仅 VPN 绑定场景）时不再回退表单，避免无限重试
	if password == "" {
		return nil, apperror.NewAppError(apperror.ErrCodeUpstreamError, "SSO 自动登录失败")
	}

	return a.loginViaForm(ctx, userID, sysUserAccount, password, vpnUser, vpnPass, vpnCookies)
}

// ---------- SSO 登录 ----------

func (a *JwxtAdapter) loginViaSSO(ctx context.Context, userID, vpnUser, vpnPass string, vpnCookies map[string]string) (map[string]string, error) {
	// 1. 触发 CAS(casSSO) → jwxt SSO：同步 jwxt 上游 → 构造 CAS 登录 URL → 取 body
	a.vpn.SyncCookies(ctx, userID, vpnUser, vpnPass, vpnCookies, vpncasDomain.JwxtHost, vpncasDomain.JwxtScheme, "/")
	casInfo, ok := vpncasDomain.VpnHashMapping["casSSO"]
	if !ok {
		return nil, apperror.NewAppError(apperror.ErrCodeInternal, "缺少 casSSO 映射")
	}
	casURL := cas.BuildCasLoginURL(casInfo, url.QueryEscape(vpncasDomain.SsoServicePath))
	body, err := a.vpn.ProxyRaw(ctx, "GET", casURL, vpnCookies, nil, nil)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "SSO 触发请求失败", err)
	}

	// 2. CAS 会话随 VPN 会话失效：命中 CAS 登录页时强制重登一次再试
	// （与表单回退/FetchIDToken 同一恢复通道；不重登则免密路径对无教务密码的用户永久失效）
	if vpncasDomain.IsVpnLoginPage(body) {
		if vpnCookies, err = a.vpn.FreshCookies(ctx, userID, vpnUser, vpnPass); err != nil {
			return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "智慧校园重新登录失败", err)
		}
		if body, err = a.vpn.ProxyRaw(ctx, "GET", casURL, vpnCookies, nil, nil); err != nil {
			return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "SSO 重试请求失败", err)
		}
	}

	// 3. 业务判定：SSO 是否已生效
	if !isJwxtLoggedInBody(body) {
		return nil, errors.New(ssoFailureReason(body))
	}

	// 4. 强制同步 post-auth cookies（跳过 pre-auth 缓存）
	postAuthCookies := a.vpn.ForceSyncCookies(ctx, userID, vpnUser, vpnPass, vpnCookies, vpncasDomain.JwxtHost, vpncasDomain.JwxtScheme, "/")
	return mergeCookieMaps(vpnCookies, postAuthCookies), nil
}

// ssoFailureReason 区分 SSO 未生效的两种成因，让生产日志能直接定位链路断点。
func ssoFailureReason(body []byte) string {
	if vpncasDomain.IsVpnLoginPage(body) {
		return "SSO 自动登录未生效: CAS 会话已失效（重登后仍返回 CAS 登录页）"
	}
	return "SSO 自动登录未生效: 返回页面不是已登录的教务主框架"
}

// ---------- 表单登录 ----------

func (a *JwxtAdapter) loginViaForm(ctx context.Context, userID, sysUserAccount, password, vpnUser, vpnPass string, vpnCookies map[string]string) (map[string]string, error) {
	preAuthCookies := a.vpn.SyncCookies(ctx, userID, vpnUser, vpnPass, vpnCookies, vpncasDomain.JwxtHost, vpncasDomain.JwxtScheme, "/")

	loginForm := map[string]string{
		"userAccount": sysUserAccount, "userPassword": "",
		"encoded": client.BuildEncoded(sysUserAccount, password),
		"pwdstr1": "", "pwdstr2": "",
	}

	loginBody, err := a.vpn.ProxyRaw(ctx, "POST",
		vpncasDomain.BuildJwxtURL(vpncasDomain.LoginToXkPath, nil), vpnCookies, loginForm, nil)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "登录请求失败", err)
	}

	// VPN 会话过期：强制重登后再试一次
	if vpncasDomain.IsVpnLoginPage(loginBody) {
		if vpnCookies, err = a.vpn.FreshCookies(ctx, userID, vpnUser, vpnPass); err != nil {
			return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "智慧校园重新登录失败", err)
		}
		loginBody, err = a.vpn.ProxyRaw(ctx, "POST",
			vpncasDomain.BuildJwxtURL(vpncasDomain.LoginToXkPath, nil), vpnCookies, loginForm, nil)
		if err != nil {
			return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "重试登录失败", err)
		}
	}

	bodyStr := string(loginBody)
	if strings.Contains(bodyStr, "<title>登录</title>") && !strings.Contains(bodyStr, "xsMain.jsp") {
		return nil, apperror.NewAppError(apperror.ErrCodeLoginFailed, "教务系统登录失败，请检查密码")
	}

	postAuthCookies := a.vpn.ForceSyncCookies(ctx, userID, vpnUser, vpnPass, vpnCookies, vpncasDomain.JwxtHost, vpncasDomain.JwxtScheme, "/")
	return mergeCookieMaps(vpnCookies, preAuthCookies, postAuthCookies), nil
}

// ---------- 工具 ----------

func isJwxtLoggedInBody(body []byte) bool {
	s := string(body)
	return (strings.Contains(s, "xsMain.jsp") || strings.Contains(s, "xsMain_new.jsp") ||
		strings.Contains(s, "教学一体化服务平台")) &&
		!strings.Contains(s, "<title>登录</title>")
}

// mergeCookieMaps 合并多个 cookie map（后者覆盖前者）
func mergeCookieMaps(srcMaps ...map[string]string) map[string]string {
	total := 0
	for _, m := range srcMaps {
		total += len(m)
	}
	r := make(map[string]string, total)
	for _, m := range srcMaps {
		maps.Copy(r, m)
	}
	return r
}
