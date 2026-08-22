package application

import (
	"context"
	"encoding/json"
	"net/url"
	"regexp"

	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/domye/campus/pkg/apperror"
)

// jwxtAppTokenRe 提取 loginSso 返回 HTML 中内嵌的 HS512 JWT token
var jwxtAppTokenRe = regexp.MustCompile(`casLogin\?token=([^&'"\s]+)`)

// JwxtAppAdapter jwxtapp（本科生教务系统 H5）适配器。
type JwxtAppAdapter struct {
	vpn VpnSessionManager
}

// NewJwxtAppAdapter 创建 jwxtapp 适配器。
func NewJwxtAppAdapter(vpn VpnSessionManager) *JwxtAppAdapter {
	return &JwxtAppAdapter{vpn: vpn}
}

// LoginJwxtApp 通过 CAS SSO 自动登录 jwxtapp，返回 HS512 JWT token
func (a *JwxtAppAdapter) LoginJwxtApp(ctx context.Context, vpnUser, vpnPass string) (string, error) {
	vpnCookies, err := a.vpn.EnsureSession(ctx, vpnUser, vpnPass)
	if err != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeUpstreamError, "智慧校园登录失败", err)
	}
	token, err := a.loginViaSSO(ctx, vpnCookies)
	if err == nil {
		return token, nil
	}
	freshCookies, rerr := a.vpn.FreshCookies(ctx, vpnUser, vpnPass)
	if rerr != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeUpstreamError, "jwxtapp 登录失败", rerr)
	}
	token, retryErr := a.loginViaSSO(ctx, freshCookies)
	if retryErr != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeUpstreamError, "jwxtapp SSO 登录失败", retryErr)
	}
	return token, nil
}

// JwxtAppRequest 通过 VPN 代理访问 jwxtapp 业务 API
func (a *JwxtAppAdapter) JwxtAppRequest(ctx context.Context, vpnUser, vpnPass, path string, params url.Values, token string) ([]byte, error) {
	vpnCookies, err := a.vpn.EnsureSession(ctx, vpnUser, vpnPass)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "智慧校园登录失败", err)
	}

	body, err := a.jwxtAppPost(ctx, vpnCookies, path, params, token)
	if err != nil {
		return nil, err
	}
	if isJwxtAppUnauthorized(body) {
		freshToken, terr := a.LoginJwxtApp(ctx, vpnUser, vpnPass)
		if terr != nil {
			return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "jwxtapp token 刷新失败", terr)
		}
		body, err = a.jwxtAppPost(ctx, vpnCookies, path, params, freshToken)
		if err != nil {
			return nil, err
		}
	}
	return body, nil
}

func (a *JwxtAppAdapter) loginViaSSO(ctx context.Context, vpnCookies map[string]string) (string, error) {
	casInfo, ok := vpncasDomain.VpnHashMapping["cas"]
	if !ok {
		return "", apperror.NewAppError(apperror.ErrCodeUpstreamError, "缺少 cas 映射")
	}
	service := url.QueryEscape(vpncasDomain.JwxtAppSsoPath)
	casURL := buildCasLoginURL(casInfo, service)

	body, err := a.vpn.Proxy(ctx, VpnProxyRequest{
		Method: "GET",
		URL:    casURL,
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

func (a *JwxtAppAdapter) jwxtAppPost(ctx context.Context, vpnCookies map[string]string, path string, params url.Values, token string) ([]byte, error) {
	base := vpncasDomain.BuildVpnURL(vpncasDomain.JwxtAppHost, vpncasDomain.JwxtAppBasePath+path, vpncasDomain.JwxtAppScheme)
	if len(params) > 0 {
		base += "?" + params.Encode()
	}
	body, err := a.vpn.Proxy(ctx, VpnProxyRequest{
		Method: "POST",
		URL:    base,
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

func isJwxtAppUnauthorized(body []byte) bool {
	var resp struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return false
	}
	return resp.Code == "401"
}
