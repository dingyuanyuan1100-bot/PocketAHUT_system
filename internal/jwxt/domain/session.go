package domain

import "bytes"

// JwxtProxyRequest jwxt 业务代理请求参数。
// UserID 为后端缓存 key；VpnUser/VpnPass 用于上游 VPN 登录；
// LoginAccount/LoginPassword 为 jwxt session 过期时的重登凭证（forceVpn 模式等于 VPN 凭证）。
type JwxtProxyRequest struct {
	UserID        string
	VpnUser       string
	VpnPass       string
	Method        string
	Path          string
	Params        map[string]string
	LoginAccount  string
	LoginPassword string
}

// IsJwxtSessionExpired 检查 jwxt 响应是否表示 session 过期。
func IsJwxtSessionExpired(body []byte) bool {
	return bytes.Contains(body, []byte("<title>登录</title>")) ||
		bytes.Contains(body, []byte("LoginToXk")) ||
		bytes.Contains(body, []byte("请先登录系统"))
}
