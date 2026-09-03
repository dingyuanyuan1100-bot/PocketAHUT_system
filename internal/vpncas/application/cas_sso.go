package application

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"strings"

	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/domye/campus/pkg/apperror"
)



// casCoordinator CAS SSO 协议协调器。
// 收敛"VPN 会话 → CAS 系统 → 会话产物"的通用协议交互：上游会话同步、buildCasLoginURL、
// CAS 触发（Location/body 两种产物）、ticket 提取、idToken JWT 解析。
// 三个 adapter 只保留各自业务判定（isDrComLoggedIn / isJwxtLoggedInBody / jwxtAppTokenRe）。
// 并发安全：无共享状态，方法内部只读写调用方传入的 cookies map。
type casCoordinator struct {
	vpn VpnSessionManager
}

// newCasCoordinator 创建 CAS 协议协调器。
func newCasCoordinator(vpn VpnSessionManager) *casCoordinator {
	return &casCoordinator{vpn: vpn}
}

// casSystem 按 key 取 CAS 系统信息。
func casSystem(key string) (vpncasDomain.VpnSystemInfo, error) {
	info, ok := vpncasDomain.VpnHashMapping[key]
	if !ok {
		return vpncasDomain.VpnSystemInfo{}, apperror.NewAppError(apperror.ErrCodeInternal, "缺少 "+key+" 映射")
	}
	return info, nil
}

// fetchIdToken 通过 CAS(cas) 换取 idToken（drcom 场景）。
// 编排：SyncCookies(cas) 初始化上游 → buildCasLoginURL → GetLocation 取 Location → ticket → idToken JWT 解析。
func (c *casCoordinator) fetchIdToken(ctx context.Context, userID, vpnUser, vpnPass string, vpnCookies map[string]string) (string, error) {
	casInfo, err := casSystem("cas")
	if err != nil {
		return "", err
	}
	c.vpn.SyncCookies(ctx, userID, vpnUser, vpnPass, vpnCookies, casInfo.Host, casInfo.Protocol, "/cas/login")

	service := url.QueryEscape(vpncasDomain.SuperAppService)
	casURL := buildCasLoginURL(casInfo, service)

	location, err := c.vpn.GetLocation(ctx, vpnCookies, casURL)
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

// jwxtSSOBody 触发 CAS(casSSO) → jwxt SSO，返回响应 body（jwxt 场景）。
// 编排：SyncCookies(jwxt) 初始化上游 → buildCasLoginURL(casSSO) → ProxyRaw 取 body。
func (c *casCoordinator) jwxtSSOBody(ctx context.Context, userID, vpnUser, vpnPass string, vpnCookies map[string]string) ([]byte, error) {
	c.vpn.SyncCookies(ctx, userID, vpnUser, vpnPass, vpnCookies, vpncasDomain.JwxtHost, vpncasDomain.JwxtScheme, "/")

	casInfo, err := casSystem("casSSO")
	if err != nil {
		return nil, err
	}
	service := url.QueryEscape(vpncasDomain.SsoServicePath)
	casURL := buildCasLoginURL(casInfo, service)

	body, err := c.vpn.ProxyRaw(ctx, "GET", casURL, vpnCookies, nil, nil)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "SSO 触发请求失败", err)
	}
	return body, nil
}

// jwxtAppSSOBody 触发 CAS(cas) → jwxtapp SSO，返回响应 body（jwxtapp 场景）。
// 编排：buildCasLoginURL(cas) → Proxy 取 body（走 VPN 会话重登循环）。
func (c *casCoordinator) jwxtAppSSOBody(ctx context.Context, userID, vpnUser, vpnPass string) ([]byte, error) {
	casInfo, err := casSystem("cas")
	if err != nil {
		return nil, err
	}
	service := url.QueryEscape(vpncasDomain.JwxtAppSsoPath)
	casURL := buildCasLoginURL(casInfo, service)

	body, err := c.vpn.Proxy(ctx, VpnProxyRequest{
		UserID:  userID,
		VpnUser: vpnUser,
		VpnPass: vpnPass,
		Method:  "GET",
		URL:     casURL,
	})
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "jwxtapp SSO 触发请求失败", err)
	}
	return body, nil
}

// ---------- 工具函数 ----------

// extractTicket 从 Location header 中提取 CAS ticket。
func extractTicket(location string) string {
	u, err := url.Parse(location)
	if err != nil {
		return ""
	}
	return u.Query().Get("ticket")
}

// extractIdToken 解析 CAS ticket（JWT 三段式）payload 中的 idToken。
func extractIdToken(ticket string) (string, error) {
	parts := strings.Split(ticket, ".")
	if len(parts) < 2 {
		return "", errors.New("ticket 格式非法")
	}
	resp, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		// RawURLEncoding 不支持 padding，失败时用 URLEncoding 重试
		resp, err = base64.URLEncoding.DecodeString(parts[1])
	}
	if err != nil {
		return "", err
	}
	var claims struct {
		IDToken string `json:"idToken"`
	}
	if err := json.Unmarshal(resp, &claims); err != nil {
		return "", err
	}
	if claims.IDToken == "" {
		return "", errors.New("ticket 中无 idToken")
	}
	return claims.IDToken, nil
}
