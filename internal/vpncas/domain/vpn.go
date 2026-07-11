package domain

// VpnCasLoginResponse VPNCAS 绑定/登录响应
type VpnCasLoginResponse struct {
	Message string `json:"message"`
}

// VpnSystemInfo 内部系统信息
type VpnSystemInfo struct {
	Hash     string // VPN Hash
	Protocol string // 内部协议 http/https
	Host     string // 内部域名
}
