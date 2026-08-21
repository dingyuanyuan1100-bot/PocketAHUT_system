package application

import (
	"context"
	"errors"
	"maps"
	"net/url"

	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/domye/campus/pkg/apperror"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
)

// VpnTransport VPN 底层传输能力，供 adapter 获取 Location header 等 VpnSessionManager 未暴露的操作。
type VpnTransport interface {
	GetLocation(ctx context.Context, cookies map[string]string, url string) (string, error)
}

// DrComAdapter Dr.COM 校园网自助系统适配器。
type DrComAdapter struct {
	vpn       VpnSessionManager
	transport VpnTransport
}

// NewDrComAdapter 创建 Dr.COM 适配器。
func NewDrComAdapter(vpn VpnSessionManager, transport VpnTransport) *DrComAdapter {
	return &DrComAdapter{vpn: vpn, transport: transport}
}

// LoginDrCom 自动认证登录 Dr.COM 校园网自助系统
func (a *DrComAdapter) LoginDrCom(ctx context.Context, vpnUser, vpnPass string) (map[string]string, error) {
	vpnCookies, err := a.vpn.EnsureSession(ctx, vpnUser, vpnPass)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "智慧校园登录失败", err)
	}

	idToken, err := a.fetchIdToken(ctx, vpnUser, vpnPass, vpnCookies)
	if err != nil {
		freshCookies, rerr := a.vpn.FreshCookies(ctx, vpnUser, vpnPass)
		if rerr != nil {
			return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "Dr.COM 自动登录失败", rerr)
		}
		idToken, err = a.fetchIdToken(ctx, vpnUser, vpnPass, freshCookies)
		if err != nil {
			return nil, err
		}
		vpnCookies = freshCookies
	}

	loginURL := vpncasDomain.BuildVpnURL(vpncasDomain.DrComHost, vpncasDomain.DrComVTokenLoginPath, vpncasDomain.DrComScheme) + "?token=" + idToken
	body, err := a.vpn.Proxy(ctx, VpnProxyRequest{
		VpnUser: vpnUser,
		VpnPass: vpnPass,
		Method:  "GET",
		URL:     loginURL,
	})
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "Dr.COM 登录请求失败", err)
	}
	if !isDrComLoggedIn(body) {
		return nil, apperror.NewAppError(apperror.ErrCodeUpstreamError, "Dr.COM 自动登录失败，token 可能已过期")
	}

	merged := vpnCookies
	if synced := a.vpn.SyncCookies(ctx, vpnUser, vpnPass, merged, vpncasDomain.DrComHost, vpncasDomain.DrComScheme, "/Self/login"); synced != nil {
		merged = mergeCookieMaps(vpnCookies, synced)
	}
	if err := a.vpn.SaveCookiesWithCode(ctx, vpnUser, extSysUserCache.DrComSysCode, merged); err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "保存 Dr.COM 会话失败", err)
	}
	return merged, nil
}

// DrComRequest 通过 VPN 代理访问 Dr.COM 业务 API
func (a *DrComAdapter) DrComRequest(ctx context.Context, vpnUser, vpnPass, method, path string, queryParams url.Values) ([]byte, error) {
	cookies, err := a.loadDrComCookies(ctx, vpnUser)
	if err != nil {
		cookies, err = a.LoginDrCom(ctx, vpnUser, vpnPass)
		if err != nil {
			return nil, err
		}
	}
	body, err := a.drcomRequestOnce(ctx, vpnUser, vpnPass, cookies, method, path, queryParams)
	if err != nil {
		return nil, err
	}
	if !isDrComLoginPage(body) {
		return body, nil
	}
	if _, rerr := a.LoginDrCom(ctx, vpnUser, vpnPass); rerr != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "Dr.COM 会话刷新失败", rerr)
	}
	freshCookies, cerr := a.loadDrComCookies(ctx, vpnUser)
	if cerr != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "Dr.COM 会话刷新失败", cerr)
	}
	body, err = a.drcomRequestOnce(ctx, vpnUser, vpnPass, freshCookies, method, path, queryParams)
	if err != nil {
		return nil, err
	}
	if isDrComLoginPage(body) {
		return nil, apperror.NewAppError(apperror.ErrCodeUpstreamError, "Dr.COM 会话持续过期，请重新绑定校园网账号")
	}
	return body, nil
}

func (a *DrComAdapter) loadDrComCookies(ctx context.Context, vpnUser string) (map[string]string, error) {
	return a.vpn.EnsureSession(ctx, vpnUser, "")
}

func (a *DrComAdapter) drcomRequestOnce(ctx context.Context, vpnUser, vpnPass string, cookies map[string]string, method, path string, queryParams url.Values) ([]byte, error) {
	freshVPN, err := a.vpn.EnsureSession(ctx, vpnUser, vpnPass)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "智慧校园登录失败", err)
	}
	maps.Copy(cookies, freshVPN)

	vpnURL := vpncasDomain.BuildVpnURL(vpncasDomain.DrComHost, path, vpncasDomain.DrComScheme)
	if len(queryParams) > 0 {
		vpnURL += "?" + queryParams.Encode()
	}
	body, err := a.vpn.Proxy(ctx, VpnProxyRequest{
		VpnUser:  vpnUser,
		VpnPass:  vpnPass,
		Method:   method,
		URL:      vpnURL,
		Headers:  map[string]string{"X-Requested-With": "XMLHttpRequest", "Accept": "application/json, text/javascript, */*; q=0.01"},
	})
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "Dr.COM 请求失败", err)
	}
	return body, nil
}

func (a *DrComAdapter) fetchIdToken(ctx context.Context, vpnUser, vpnPass string, vpnCookies map[string]string) (string, error) {
	casInfo, ok := vpncasDomain.VpnHashMapping["cas"]
	if !ok {
		return "", errors.New("缺少 cas 映射")
	}
	a.vpn.SyncCookies(ctx, vpnUser, vpnPass, vpnCookies, casInfo.Host, casInfo.Protocol, "/cas/login")

	service := url.QueryEscape(vpncasDomain.SuperAppService)
	casURL := buildCasLoginURL(casInfo, service)

	location, err := a.transport.GetLocation(ctx, vpnCookies, casURL)
	if err != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeUpstreamError, "CAS ticket 获取失败", err)
	}
	ticket := extractTicket(location)
	if ticket == "" {
		return "", apperror.NewAppError(apperror.ErrCodeUpstreamError, "CAS 未返回 ticket")
	}
	idToken, err := extractIdToken(ticket)
	if err != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeUpstreamError, "解析 idToken 失败", err)
	}
	return idToken, nil
}
