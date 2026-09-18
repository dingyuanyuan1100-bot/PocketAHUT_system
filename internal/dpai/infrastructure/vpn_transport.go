package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"maps"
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
	FreshCookies(ctx context.Context, userID, vpnUser, vpnPass string) (map[string]string, error)
	SyncCookies(ctx context.Context, userID, vpnUser, vpnPass string, cookies map[string]string, host, scheme, path string) map[string]string
}

// credentialProvider VPNTransport 对绑定凭证解析的最小依赖面。
type credentialProvider interface {
	ResolveByUserID(ctx context.Context, userID, sysCode, notBoundMsg string) (account, password string, err error)
}

// VPNTransport 把 dpai 上游请求改写到智慧校园 VPN 隧道。
// 从请求上下文取 userID → 解析凭证 → 建立 VPN 会话 → 重写 URL 并注入 cookies。
// 安工小智恒经 VPN 访问；上下文缺失 userID 视为错误。
// SSE 流式因不解析响应体而天然透传。
// 并发安全：无共享可变状态；会话复用由 vpncas singleflight 保证。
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
	// 同步目标系统的 VPN cookie（与 jwxt/drcom 适配器一致）。
	synced := t.vpn.SyncCookies(req.Context(), userID, account, password, cookies, host, "https", req.URL.Path)
	if synced != nil {
		maps.Copy(cookies, synced)
	}
	vpnReq := rewriteToVPN(req, host, cookies)
	resp, err := t.base.RoundTrip(vpnReq)
	if err != nil {
		return nil, err
	}
	// VPN 302 = 会话失效：强制重登 → 重试一次。
	if resp.StatusCode == http.StatusFound || resp.StatusCode == http.StatusMovedPermanently {
		_ = resp.Body.Close()
		fresh, ferr := t.vpn.FreshCookies(req.Context(), userID, account, password)
		if ferr != nil {
			return nil, fmt.Errorf("VPN 重新登录失败: %w", ferr)
		}
		synced := t.vpn.SyncCookies(req.Context(), userID, account, password, fresh, host, "https", req.URL.Path)
		if synced != nil {
			maps.Copy(fresh, synced)
		}
		return t.base.RoundTrip(rewriteToVPN(req, host, fresh))
	}
	return resp, nil
}

// rewriteToVPN 返回重写到 vpncas 网关 URL 的请求副本，并注入 VPN cookies。
func rewriteToVPN(req *http.Request, host string, cookies map[string]string) *http.Request {
	vpnURL, err := url.Parse(vpncasDomain.BuildVpnURL(host, req.URL.Path, "https"))
	if err != nil {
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
