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
	"net/url"
	"strings"

	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/strutil"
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

// FetchIDToken 通过 CAS(cas) 换取 idToken（Dr.COM 场景）。
// 编排：SyncCookies(cas) 初始化上游 → BuildCasLoginURL → GetLocation 取 Location → ticket → idToken JWT 解析。
// 不做重试：CAS 会话失效时本方法直接返回错误，由调用方 FreshCookies 重登后重试
// （参见 network.DrComAdapter.fetchIDTokenWithRelogin）；新增调用方必须自己补这一步。
func (c *Coordinator) FetchIDToken(ctx context.Context, proxyCaller ProxyCaller, userID, vpnUser, vpnPass string, vpnCookies map[string]string) (string, error) {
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
	idToken, err := ExtractIDToken(ticket)
	if err != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeUpstreamError, "解析 idToken 失败", err)
	}
	return idToken, nil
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

// ExtractIDToken 解析 CAS ticket（JWT 三段式）payload 中的 idToken。
func ExtractIDToken(ticket string) (string, error) {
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
	return strutil.Build(vpncasDomain.VpnCasBaseURL, "/", info.Protocol, "/", info.Hash, vpncasDomain.SsoLoginPath, "?service=", service)
}
