package types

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

// VpnHashMapping 已知 VPN Hash 映射表
// 动态计算: common.DomainToVpnHash(host) 可获得所有系统的 hash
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
