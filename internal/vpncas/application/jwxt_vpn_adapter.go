package application

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"net/url"

	"github.com/domye/campus/internal/client"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
	vpncasParser "github.com/domye/campus/internal/vpncas/infrastructure/parser"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/logger"
)

// JwxtVpnAdapter 教务系统 VPN 登录适配器。
// 封装 jwxt 特有的 SSO 登录与表单登录逻辑，VPN Core 不再包含教务系统语义。
type JwxtVpnAdapter struct {
	vpn       VpnSessionManager
	transport VpnTransport
}

// NewJwxtVpnAdapter 创建教务系统 VPN 适配器。
func NewJwxtVpnAdapter(vpn VpnSessionManager, transport VpnTransport) *JwxtVpnAdapter {
	return &JwxtVpnAdapter{vpn: vpn, transport: transport}
}

// LoginVPN 完成 VPN 侧登录（SSO 优先，表单回退），返回合并 cookies。
// password 为空时仅走 SSO，失败不回退表单。
func (a *JwxtVpnAdapter) LoginVPN(ctx context.Context, sysUserAccount, password, vpnUser, vpnPass string) (map[string]string, error) {
	vpnCookies, err := a.vpn.EnsureSession(ctx, vpnUser, vpnPass)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "智慧校园登录失败", err)
	}

	// 优先走 SSO 自动登录（cas.ahut.edu.cn），免 jwxt 密码
	if ssoCookies, ssoErr := a.loginViaSSO(ctx, vpnUser, vpnPass, vpnCookies); ssoErr == nil {
		return ssoCookies, nil
	} else {
		logger.SysLog(fmt.Sprintf("[VPN] SSO 自动登录失败: %v", ssoErr))
	}

	// 无 jwxt 密码（forceVpn 仅 VPN 绑定场景）时不再回退表单，避免无限重试
	if password == "" {
		return nil, apperror.NewAppError(apperror.ErrCodeUpstreamError, "SSO 自动登录失败")
	}

	return a.loginViaForm(ctx, sysUserAccount, password, vpnUser, vpnPass, vpnCookies)
}

// ---------- SSO 登录 ----------

func (a *JwxtVpnAdapter) loginViaSSO(ctx context.Context, vpnUser, vpnPass string, vpnCookies map[string]string) (map[string]string, error) {
	// 1. 初始化 jwxt 上游会话
	a.vpn.SyncCookies(ctx, vpnUser, vpnPass, vpnCookies, vpncasDomain.JwxtHost, vpncasDomain.JwxtScheme, "/")

	// 2. 访问 cas.ahut.edu.cn/cas/login 触发 CAS→jwxt SSO 自动登录
	casInfo, ok := vpncasDomain.VpnHashMapping["casSSO"]
	if !ok {
		return nil, errors.New("缺少 casSSO 映射")
	}
	service := url.QueryEscape(vpncasDomain.SsoServicePath)
	casURL := buildCasLoginURL(casInfo, service)
	body, err := a.vpn.ProxyRaw(ctx, "GET", casURL, vpnCookies, nil, nil)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "SSO 触发请求失败", err)
	}

	// 3. 校验 SSO 是否成功
	if !isJwxtLoggedInBody(body) {
		return nil, errors.New("SSO 自动登录未生效")
	}

	// 4. 强制同步 post-auth cookies（跳过 pre-auth 缓存）
	postAuthCookies := a.vpn.ForceSyncCookies(ctx, vpnUser, vpnPass, vpnCookies, vpncasDomain.JwxtHost, vpncasDomain.JwxtScheme, "/")
	return mergeCookieMaps(vpnCookies, postAuthCookies), nil
}

// ---------- 表单登录 ----------

func (a *JwxtVpnAdapter) loginViaForm(ctx context.Context, sysUserAccount, password, vpnUser, vpnPass string, vpnCookies map[string]string) (map[string]string, error) {
	preAuthCookies := a.vpn.SyncCookies(ctx, vpnUser, vpnPass, vpnCookies, vpncasDomain.JwxtHost, vpncasDomain.JwxtScheme, "/")

	loginForm := map[string]string{
		"userAccount": sysUserAccount, "userPassword": "",
		"encoded":     client.BuildEncoded(sysUserAccount, password),
		"pwdstr1":     "", "pwdstr2": "",
	}

	loginBody, err := a.vpn.ProxyRaw(ctx, "POST",
		vpncasDomain.BuildJwxtURL(vpncasDomain.LoginToXkPath, nil), vpnCookies, loginForm, nil)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "登录请求失败", err)
	}

	// VPN 会话过期时清凭证后重试
	if vpncasParser.IsVpnLoginPage(loginBody) {
		_ = a.vpn.DeleteCredential(ctx, vpnUser, extSysUserCache.VpnCasSysCode)
		if vpnCookies, err = a.vpn.EnsureSession(ctx, vpnUser, vpnPass); err != nil {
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

	postAuthCookies := a.vpn.ForceSyncCookies(ctx, vpnUser, vpnPass, vpnCookies, vpncasDomain.JwxtHost, vpncasDomain.JwxtScheme, "/")
	return mergeCookieMaps(vpnCookies, preAuthCookies, postAuthCookies), nil
}

// ---------- 工具 ----------

func isJwxtLoggedInBody(body []byte) bool {
	s := string(body)
	return (strings.Contains(s, "xsMain.jsp") || strings.Contains(s, "xsMain_new.jsp") ||
		strings.Contains(s, "教学一体化服务平台")) &&
		!strings.Contains(s, "<title>登录</title>")
}


