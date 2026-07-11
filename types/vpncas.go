package types

import vpncasdomain "github.com/domye/campus/internal/vpncas/domain"

// 类型别名（定义在 internal/vpncas/domain/types.go）

type (
	VpnCasLoginResponse = vpncasdomain.VpnCasLoginResponse
	VpnSystemInfo       = vpncasdomain.VpnSystemInfo
)

// VpnHashMapping 已知 VPN Hash 映射表
// 留在 types/ 包中因为初始化依赖 DomainToVpnHash（定义在同包 vpncas_hash.go）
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
