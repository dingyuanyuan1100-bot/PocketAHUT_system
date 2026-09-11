package domain

import "bytes"

// IsVpnLoginPage 检查响应是否为 VPN 登录页。
func IsVpnLoginPage(body []byte) bool {
	// 使用 bytes.Contains 避免多次 string() 拷贝（代理请求热路径）
	return bytes.Contains(body, []byte(`name="execution"`)) &&
		bytes.Contains(body, []byte(`name="username"`)) &&
		bytes.Contains(body, []byte(`name="password"`))
}
