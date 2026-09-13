package application

import (
	"context"
	"encoding/json"
	"net/url"
	"regexp"

	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/internal/vpncas/cas"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/domye/campus/pkg/apperror"
)

// jwxtAppTokenRe 提取 loginSso 返回 HTML 中内嵌的 HS512 JWT token
var jwxtAppTokenRe = regexp.MustCompile(`casLogin\?token=([^&'"\s]+)`)

// JwxtAppAdapter jwxtapp（本科生教务系统 H5）适配器。
type JwxtAppAdapter struct {
	vpn vpncasApp.VpnSessionManager
}

// NewJwxtAppAdapter 创建 jwxtapp 适配器。
func NewJwxtAppAdapter(vpn vpncasApp.VpnSessionManager) *JwxtAppAdapter {
	return &JwxtAppAdapter{vpn: vpn}
}

// LoginJwxtApp 通过 CAS SSO 自动登录 jwxtapp，返回 HS512 JWT token
func (a *JwxtAppAdapter) LoginJwxtApp(ctx context.Context, userID, vpnUser, vpnPass string) (string, error) {
	token, err := a.loginViaSSO(ctx, userID, vpnUser, vpnPass)
	if err == nil {
		return token, nil
	}
	// 首次 SSO 失败：强制重登 VPN（FreshCookies 持久化新凭证）后重试一次。
	if _, rerr := a.vpn.FreshCookies(ctx, userID, vpnUser, vpnPass); rerr != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeUpstreamError, "jwxtapp 登录失败", rerr)
	}
	token, retryErr := a.loginViaSSO(ctx, userID, vpnUser, vpnPass)
	if retryErr != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeUpstreamError, "jwxtapp SSO 登录失败", retryErr)
	}
	return token, nil
}

// JwxtAppRequest 通过 VPN 代理访问 jwxtapp 业务 API
func (a *JwxtAppAdapter) JwxtAppRequest(ctx context.Context, userID, vpnUser, vpnPass, path string, params url.Values, token string) ([]byte, error) {
	body, err := a.jwxtAppPost(ctx, userID, vpnUser, vpnPass, path, params, token)
	if err != nil {
		return nil, err
	}
	if isJwxtAppUnauthorized(body) {
		freshToken, terr := a.LoginJwxtApp(ctx, userID, vpnUser, vpnPass)
		if terr != nil {
			return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "jwxtapp token 刷新失败", terr)
		}
		body, err = a.jwxtAppPost(ctx, userID, vpnUser, vpnPass, path, params, freshToken)
		if err != nil {
			return nil, err
		}
	}
	return body, nil
}

func (a *JwxtAppAdapter) loginViaSSO(ctx context.Context, userID, vpnUser, vpnPass string) (string, error) {
	// 触发 CAS(cas) → jwxtapp SSO：构造 CAS 登录 URL → Proxy 取 body（凭证经 Proxy 循环 EnsureSession）
	casInfo, ok := vpncasDomain.VpnHashMapping["cas"]
	if !ok {
		return "", apperror.NewAppError(apperror.ErrCodeInternal, "缺少 cas 映射")
	}
	casURL := cas.BuildCasLoginURL(casInfo, url.QueryEscape(vpncasDomain.JwxtAppSsoPath))
	body, err := a.Proxy(ctx, cas.ProxyRequest{
		UserID:  userID,
		VpnUser: vpnUser,
		VpnPass: vpnPass,
		Method:  "GET",
		URL:     casURL,
	})
	if err != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeUpstreamError, "jwxtapp SSO 触发请求失败", err)
	}

	m := jwxtAppTokenRe.FindSubmatch(body)
	if len(m) < 2 {
		return "", apperror.NewAppError(apperror.ErrCodeUpstreamError, "jwxtapp SSO 未返回 token")
	}
	return string(m[1]), nil
}

func (a *JwxtAppAdapter) jwxtAppPost(ctx context.Context, userID, vpnUser, vpnPass, path string, params url.Values, token string) ([]byte, error) {
	base := vpncasDomain.BuildVpnURL(vpncasDomain.JwxtAppHost, vpncasDomain.JwxtAppBasePath+path, vpncasDomain.JwxtAppScheme)
	if len(params) > 0 {
		base += "?" + params.Encode()
	}
	body, err := a.vpn.Proxy(ctx, vpncasApp.VpnProxyRequest{
		UserID:  userID,
		VpnUser: vpnUser,
		VpnPass: vpnPass,
		Method:  "POST",
		URL:     base,
		Headers: map[string]string{
			"token":         token,
			"Content-Type":  "application/x-www-form-urlencoded;charset=UTF-8",
			"Cache-Control": "no-cache",
		},
	})
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "jwxtapp 请求失败", err)
	}
	return body, nil
}

func (a *JwxtAppAdapter) Proxy(ctx context.Context, req cas.ProxyRequest) ([]byte, error) {
	return a.vpn.Proxy(ctx, vpncasApp.VpnProxyRequest{
		UserID:  req.UserID,
		VpnUser: req.VpnUser,
		VpnPass: req.VpnPass,
		Method:  req.Method,
		URL:     req.URL,
	})
}

func isJwxtAppUnauthorized(body []byte) bool {
	var resp struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return false
	}
	return resp.Code == "401"
}
