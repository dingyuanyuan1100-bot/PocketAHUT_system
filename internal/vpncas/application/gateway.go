package application

import "context"

// VpnCasGateway VPN 网关 HTTP 客户端接口。
type VpnCasGateway interface {
	// LoginFlow 执行 CAS 登录流程，返回登录成功的 cookies（不含 Redis 持久化）
	LoginFlow(ctx context.Context, sysUserAccount, password string) (map[string]string, error)
	// CookieSyncRequest 执行一次 Cookie 同步 HTTP 请求，返回原始响应体
	CookieSyncRequest(ctx context.Context, cookies map[string]string, host, scheme, path string) ([]byte, error)
	// ProxyRequest 执行一次 VPN 代理请求（不含会话管理和重试）
	ProxyRequest(ctx context.Context, method, vpnURL string, cookies map[string]string, formBody, headers map[string]string) ([]byte, error)
	// TriggerSession 触发目标系统的 VPN 会话初始化
	TriggerSession(ctx context.Context, cookies map[string]string, host, scheme string)
	// GetLocation 执行一次不跟随重定向的 GET，返回响应头 Location（用于 CAS ticket 提取）
	GetLocation(ctx context.Context, cookies map[string]string, url string) (string, error)
}
