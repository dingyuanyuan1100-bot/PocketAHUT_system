package application

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
)

// dpaiVPNNotBoundMsg 未绑定智慧校园时的用户提示（与其它模块措辞一致）。
const dpaiVPNNotBoundMsg = "智慧校园未绑定，请先绑定智慧校园账号"

// vpnSessionProvider VPNTransport 对 vpncas 会话能力的最小依赖面。
type vpnSessionProvider interface {
	EnsureSession(ctx context.Context, userID, vpnUser, vpnPass string) (map[string]string, error)
}

// credentialProvider VPNTransport 对绑定凭证解析的最小依赖面。
type credentialProvider interface {
	ResolveByUserID(ctx context.Context, userID, sysCode, notBoundMsg string) (account, password string, err error)
}

// VPNTransport 把 dpai 上游请求改写到智慧校园 VPN 隧道：
// 从请求上下文取 userID → 解析该用户智慧校园凭证 → 复用/建立 VPN 会话 →
// 把 host/path 重写为 vpncas 网关 URL 并注入 VPN cookies。
//
// 安工小智上游为校内域名，恒经 VPN 访问；上下文缺失 userID 视为错误（不静默直连）。
// 这是“网络可达层”适配，不改变 dpai 自身的 token 认证（access_token / Django token 逻辑不变），
// SSE 流式响应因不解析响应体而天然透传。
// 并发安全：无共享可变状态；会话复用由 vpncas 的 singleflight 保证。
type VPNTransport struct {
	base  http.RoundTripper
	vpn   vpnSessionProvider
	creds credentialProvider
}

// NewVPNTransport 构造 VPN 隧道传输层。
func NewVPNTransport(base http.RoundTripper, vpn vpnSessionProvider, creds credentialProvider) *VPNTransport {
	return &VPNTransport{base: base, vpn: vpn, creds: creds}
}

// RoundTrip 实现 http.RoundTripper。
func (t *VPNTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	userID, ok := dpaiDomain.UserIDFromContext(req.Context())
	if !ok {
		return nil, errors.New("缺少用户标识，无法建立智慧校园 VPN 隧道")
	}

	host := req.URL.Hostname()
	account, password, err := t.creds.ResolveByUserID(req.Context(), userID, extSysUserCache.VpnCasSysCode, dpaiVPNNotBoundMsg)
	if err != nil {
		return nil, err
	}
	cookies, err := t.vpn.EnsureSession(req.Context(), userID, account, password)
	if err != nil {
		return nil, err
	}
	return t.base.RoundTrip(rewriteToVPN(req, host, cookies))
}

// rewriteToVPN 返回重写到 vpncas 网关 URL 的请求副本（不改动入参），并注入 VPN cookies。
func rewriteToVPN(req *http.Request, host string, cookies map[string]string) *http.Request {
	vpnURL, err := url.Parse(vpncasDomain.BuildVpnURL(host, req.URL.Path, "https"))
	if err != nil {
		// BuildVpnURL 只拼接已知常量域与已解析路径，正常不会失败；失败即原样透传由 base 暴露错误。
		return req
	}
	vpnURL.RawQuery = req.URL.RawQuery

	clone := req.Clone(req.Context())
	clone.URL = vpnURL
	clone.Host = ""
	for name, value := range cookies {
		clone.AddCookie(&http.Cookie{Name: name, Value: value})
	}
	return clone
}
