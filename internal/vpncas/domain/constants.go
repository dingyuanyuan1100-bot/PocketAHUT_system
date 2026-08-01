package domain

// VPN 网关与内部系统常量（避免魔法字符串散落）
const (
	// JwxtHost jwxt 教务系统内部域名
	JwxtHost = "jwxt.ahut.edu.cn"
	// JwxtScheme jwxt 内部协议（VPN 网关按 http 发布）
	JwxtScheme = "http"
	// CasSSOHost jwxt SSO 登录使用的 CAS 域名（与统一认证 cas.paas 不同）
	CasSSOHost = "cas.ahut.edu.cn"
	// SsoServicePath jwxt SSO service 参数（CAS 登录成功后的回跳地址）
	SsoServicePath = "http://jwxt.ahut.edu.cn/jsxsd/sso.jsp"
	// SsoLoginPath cas/login 路径（不含域名）
	SsoLoginPath = "/cas/login"
	// LoginToXkPath jwxt 表单登录路径
	LoginToXkPath = "/jsxsd/xk/LoginToXk"
)
