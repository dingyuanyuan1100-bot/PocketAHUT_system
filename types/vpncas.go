package types

// VpnCasLoginResponse VPNCAS 绑定/登录响应
type VpnCasLoginResponse struct {
	Message string `json:"message"`
}

// VpnCasCookieSyncRequest Cookie 同步请求
type VpnCasCookieSyncRequest struct {
	Host   string `json:"host"   binding:"required"` // 内部系统域名，如 jwxt.ahut.edu.cn
	Scheme string `json:"scheme" binding:"required"` // 协议 http/https
	Path   string `json:"path"`                      // 内部路径（可选，默认 /）
}

// VpnCasCookieSyncResponse Cookie 同步响应
type VpnCasCookieSyncResponse struct {
	Cookies map[string]string `json:"cookies"` // 同步后的 cookies
}

// VpnCasBuildURLRequest 构建 VPN 代理 URL 请求
type VpnCasBuildURLRequest struct {
	System string `json:"system" binding:"required"` // 系统标识，如 jwxt、jwc
	Path   string `json:"path" binding:"required"`   // 内部路径，如 /jsxsd/xk/LoginToXk
}

// VpnCasBuildURLResponse 构建 VPN 代理 URL 响应
type VpnCasBuildURLResponse struct {
	URL string `json:"url"`
}

// VpnSystemInfo 内部系统信息
type VpnSystemInfo struct {
	Hash     string // VPN Hash
	Protocol string // 内部协议 http/https
	Host     string // 内部域名
}

// VpnHashMapping 已知 VPN Hash 映射表
// 动态计算: common.DomainToVpnHash(host) 可获得所有系统的 hash
// 这里列出常用系统便于快速查找，也支持通过 hash 反查域名
var VpnHashMapping = map[string]VpnSystemInfo{
	"cas": {
		Hash:     DomainToVpnHash("cas.paas.ahut.edu.cn"),
		Protocol: "https",
		Host:     "cas.paas.ahut.edu.cn",
	},
	"jwxt": {
		Hash:     DomainToVpnHash("jwxt.ahut.edu.cn"),
		Protocol: "http",
		Host:     "jwxt.ahut.edu.cn",
	},
	"jwc": {
		Hash:     DomainToVpnHash("jwc.ahut.edu.cn"),
		Protocol: "https",
		Host:     "jwc.ahut.edu.cn",
	},
	"smart": {
		Hash:     DomainToVpnHash("smart.ahut.edu.cn"),
		Protocol: "https",
		Host:     "smart.ahut.edu.cn",
	},
	"jxpg": {
		Hash:     DomainToVpnHash("jxpg.ahut.edu.cn"),
		Protocol: "https",
		Host:     "jxpg.ahut.edu.cn",
	},
	"xnfz": {
		Hash:     DomainToVpnHash("xnfz.ahut.edu.cn"),
		Protocol: "https",
		Host:     "xnfz.ahut.edu.cn",
	},
	"www": {
		Hash:     DomainToVpnHash("www.ahut.edu.cn"),
		Protocol: "https",
		Host:     "www.ahut.edu.cn",
	},
}

// VpnHashToSystem 根据 hash + protocol 查找对应的系统标识
func VpnHashToSystem(hash, protocol string) (key string, info VpnSystemInfo, ok bool) {
	for k, v := range VpnHashMapping {
		if v.Hash == hash && v.Protocol == protocol {
			return k, v, true
		}
	}
	return "", VpnSystemInfo{}, false
}

// VpnHashToSystemByHost 根据 host + protocol 查找对应的系统标识
func VpnHashToSystemByHost(host, protocol string) (key string, info VpnSystemInfo, ok bool) {
	for k, v := range VpnHashMapping {
		if v.Host == host && v.Protocol == protocol {
			return k, v, true
		}
	}
	return "", VpnSystemInfo{}, false
}
