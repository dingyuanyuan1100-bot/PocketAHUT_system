// Package cas provides CAS SSO protocol coordination for VPN adapters.
//
// It encapsulates the generic "VPN session → CAS system → session product" protocol
// interaction: upstream session sync, CAS login URL construction, CAS trigger
// (Location/body products), ticket extraction, and idToken JWT parsing.
//
// Concurrent-safe: no shared state; methods only read/write cookies maps passed by callers.
package cas

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"

	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/domye/campus/pkg/apperror"
)

// VpnClient CAS 协调所需的 VPN 会话管理接口子集。
type VpnClient interface {
	SyncCookies(ctx context.Context, userID, vpnUser, vpnPass string, cookies map[string]string, host, scheme, path string) map[string]string
	GetLocation(ctx context.Context, cookies map[string]string, url string) (string, error)
	ProxyRaw(ctx context.Context, method, url string, cookies map[string]string, formBody, headers map[string]string) ([]byte, error)
}

// ProxyCaller 提供 Proxy 方法，供 CAS 协调器在需要代理请求时调用。
type ProxyCaller interface {
	Proxy(ctx context.Context, req ProxyRequest) ([]byte, error)
}

// ProxyRequest CAS 协调器使用的代理请求参数。
type ProxyRequest struct {
	UserID  string
	VpnUser string
	VpnPass string
	Method  string
	URL     string
}

// Coordinator CAS SSO 协调器，收敛"VPN 会话 → CAS 系统 → 会话产物"的通用协议交互。
// 并发安全：无共享状态，方法内部只读写调用方传入的 cookies map。
type Coordinator struct {
	vpn VpnClient
}

// NewCoordinator 创建 CAS 协调器。
func NewCoordinator(vpn VpnClient) *Coordinator {
	return &Coordinator{vpn: vpn}
}

// casSystem 按 key 取 CAS 系统信息。
func casSystem(key string) (vpncasDomain.VpnSystemInfo, error) {
	info, ok := vpncasDomain.VpnHashMapping[key]
	if !ok {
		return vpncasDomain.VpnSystemInfo{}, apperror.NewAppError(apperror.ErrCodeInternal, "缺少 "+key+" 映射")
	}
	return info, nil
}

// FetchIdToken 通过 CAS(cas) 换取 idToken（Dr.COM 场景）。
// 编排：SyncCookies(cas) 初始化上游 → BuildCasLoginURL → GetLocation 取 Location → ticket → idToken JWT 解析。
func (c *Coordinator) FetchIdToken(ctx context.Context, proxyCaller ProxyCaller, userID, vpnUser, vpnPass string, vpnCookies map[string]string) (string, error) {
	casInfo, err := casSystem("cas")
	if err != nil {
		return "", err
	}
	c.vpn.SyncCookies(ctx, userID, vpnUser, vpnPass, vpnCookies, casInfo.Host, casInfo.Protocol, "/cas/login")

	service := url.QueryEscape(vpncasDomain.SuperAppService)
	casURL := BuildCasLoginURL(casInfo, service)

	location, err := c.vpn.GetLocation(ctx, vpnCookies, casURL)
	if err != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeUpstreamError, "CAS ticket 获取失败", err)
	}
	ticket := ExtractTicket(location)
	if ticket == "" {
		return "", apperror.NewAppError(apperror.ErrCodeUpstreamError, "CAS 未返回 ticket")
	}
	idToken, err := ExtractIdToken(ticket)
	if err != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeUpstreamError, "解析 idToken 失败", err)
	}
	return idToken, nil
}

// JwxtSSOBody 触发 CAS(casSSO) → jwxt SSO，返回响应 body（jwxt 场景）。
// 编排：SyncCookies(jwxt) 初始化上游 → BuildCasLoginURL(casSSO) → ProxyRaw 取 body。
func (c *Coordinator) JwxtSSOBody(ctx context.Context, userID, vpnUser, vpnPass string, vpnCookies map[string]string) ([]byte, error) {
	c.vpn.SyncCookies(ctx, userID, vpnUser, vpnPass, vpnCookies, vpncasDomain.JwxtHost, vpncasDomain.JwxtScheme, "/")

	casInfo, err := casSystem("casSSO")
	if err != nil {
		return nil, err
	}
	service := url.QueryEscape(vpncasDomain.SsoServicePath)
	casURL := BuildCasLoginURL(casInfo, service)

	body, err := c.vpn.ProxyRaw(ctx, "GET", casURL, vpnCookies, nil, nil)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "SSO 触发请求失败", err)
	}
	return body, nil
}

// JwxtAppSSOBody 触发 CAS(cas) → jwxtapp SSO，返回响应 body（jwxtapp 场景）。
// 编排：BuildCasLoginURL(cas) → Proxy 取 body（走 VPN 会话重登循环）。
func (c *Coordinator) JwxtAppSSOBody(ctx context.Context, proxyCaller ProxyCaller, userID, vpnUser, vpnPass string) ([]byte, error) {
	casInfo, err := casSystem("cas")
	if err != nil {
		return nil, err
	}
	service := url.QueryEscape(vpncasDomain.JwxtAppSsoPath)
	casURL := BuildCasLoginURL(casInfo, service)

	body, err := proxyCaller.Proxy(ctx, ProxyRequest{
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

// ExtractTicket 从 Location header 中提取 CAS ticket。
func ExtractTicket(location string) string {
	u, err := url.Parse(location)
	if err != nil {
		return ""
	}
	return u.Query().Get("ticket")
}

// ExtractIdToken 解析 CAS ticket（JWT 三段式）payload 中的 idToken。
func ExtractIdToken(ticket string) (string, error) {
	parts := strings.Split(ticket, ".")
	if len(parts) < 2 {
		return "", errors.New("ticket 格式非法")
	}
	resp, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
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

// BuildCasLoginURL 构造 CAS 登录 URL（service 参数需先 url.QueryEscape）。
func BuildCasLoginURL(info vpncasDomain.VpnSystemInfo, service string) string {
	return fmt.Sprintf("%s/%s/%s%s?service=%s", vpncasDomain.VpnCasBaseURL, info.Protocol, info.Hash, vpncasDomain.SsoLoginPath, service)
}
