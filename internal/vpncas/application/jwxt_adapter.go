package application

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"

	"github.com/domye/campus/internal/client"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/domye/campus/internal/vpncas/cas"
	vpncasParser "github.com/domye/campus/internal/vpncas/infrastructure/parser"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/logger"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
)

// JwxtProxyRequest jwxt 业务代理请求参数。
// UserID 为后端缓存 key；VpnUser/VpnPass 用于上游 VPN 登录；
// LoginAccount/LoginPassword 为 jwxt session 过期时的重登凭证（forceVpn 模式等于 VPN 凭证）。
type JwxtProxyRequest struct {
	UserID        string
	VpnUser       string
	VpnPass       string
	Method        string
	Path          string
	Params        map[string]string
	LoginAccount  string
	LoginPassword string
}

// JwxtAdapter 教务系统 VPN 适配器。
// 封装 jwxt 特有的 SSO/表单登录与业务请求编排，VPN Core 不再包含教务系统语义。
type JwxtAdapter struct {
	vpn VpnSessionManager
	cas *cas.Coordinator
}

// NewJwxtAdapter 创建教务系统 VPN 适配器。
func NewJwxtAdapter(vpn VpnSessionManager) *JwxtAdapter {
	return &JwxtAdapter{vpn: vpn, cas: cas.NewCoordinator(vpn)}
}

// JwxtRequest 通过 VPN 代理请求 jwxt 业务接口，session 过期自动 SSO/表单重登。
func (a *JwxtAdapter) JwxtRequest(ctx context.Context, req JwxtProxyRequest) ([]byte, error) {
	vpnURL := vpncasDomain.BuildJwxtURL(req.Path, req.Params)
	return a.vpn.Proxy(ctx, VpnProxyRequest{
		UserID:   req.UserID,
		VpnUser:   req.VpnUser,
		VpnPass:   req.VpnPass,
		Method:    req.Method,
		URL:       vpnURL,
		IsExpired: IsJwxtSessionExpired,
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
	if ssoCookies, ssoErr := a.loginViaSSO(ctx, userID, vpnUser, vpnPass, vpnCookies); ssoErr == nil {
		return ssoCookies, nil
	} else {
		logger.SysLog(fmt.Sprintf("[VPN] SSO 自动登录失败: %v", ssoErr))
	}

	// 无 jwxt 密码（forceVpn 仅 VPN 绑定场景）时不再回退表单，避免无限重试
	if password == "" {
		return nil, apperror.NewAppError(apperror.ErrCodeUpstreamError, "SSO 自动登录失败")
	}

	return a.loginViaForm(ctx, userID, sysUserAccount, password, vpnUser, vpnPass, vpnCookies)
}

// ---------- SSO 登录 ----------

func (a *JwxtAdapter) loginViaSSO(ctx context.Context, userID, vpnUser, vpnPass string, vpnCookies map[string]string) (map[string]string, error) {
	// 1. 协调器触发 CAS→jwxt SSO：同步上游 + BuildCasLoginURL(casSSO) + 取 body
	body, err := a.cas.JwxtSSOBody(ctx, userID, vpnUser, vpnPass, vpnCookies)
	if err != nil {
		return nil, err
	}

	// 2. 业务判定：SSO 是否已生效
	if !isJwxtLoggedInBody(body) {
		return nil, errors.New("SSO 自动登录未生效")
	}

	// 3. 强制同步 post-auth cookies（跳过 pre-auth 缓存）
	postAuthCookies := a.vpn.ForceSyncCookies(ctx, userID, vpnUser, vpnPass, vpnCookies, vpncasDomain.JwxtHost, vpncasDomain.JwxtScheme, "/")
	return mergeCookieMaps(vpnCookies, postAuthCookies), nil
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

	// VPN 会话过期时清凭证后重试
	if vpncasParser.IsVpnLoginPage(loginBody) {
		_ = a.vpn.DeleteCredential(ctx, userID, extSysUserCache.VpnCasSysCode)
		if vpnCookies, err = a.vpn.EnsureSession(ctx, userID, vpnUser, vpnPass); err != nil {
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

// IsJwxtSessionExpired 检查 jwxt 响应是否表示 session 过期（供 jwxt 模块与 Proxy.IsExpired 使用）。
func IsJwxtSessionExpired(body []byte) bool {
	return bytes.Contains(body, []byte("<title>登录</title>")) ||
		bytes.Contains(body, []byte("LoginToXk")) ||
		bytes.Contains(body, []byte("请先登录系统"))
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
