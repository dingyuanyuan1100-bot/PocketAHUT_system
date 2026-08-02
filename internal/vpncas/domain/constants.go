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

	// JwxtAppHost jwxtapp 智慧教务内部域名（本科生教务系统 H5 应用）
	JwxtAppHost = "jwxtapp.ahut.edu.cn"
	// JwxtAppScheme jwxtapp 内部协议
	JwxtAppScheme = "https"
	// JwxtAppSsoPath jwxtapp SSO 入口（CAS 登录成功后的回跳地址）
	JwxtAppSsoPath = "https://jwxtapp.ahut.edu.cn/njwhd/loginSso"
	// JwxtAppBasePath jwxtapp 业务 API 基础路径（不含域名）
	JwxtAppBasePath = "/njwhd"

	// DrComHost 校园网自助服务（Dr.COM）内部域名
	DrComHost = "zzportalapp.ahut.edu.cn"
	// DrComScheme Dr.COM 内部协议
	DrComScheme = "https"
	// DrComLoginPath Dr.COM 账号密码登录接口（MD5 密码传输）
	DrComLoginPath = "/Self/login/verify"
	// DrComVTokenLoginPath Dr.COM token 自动登录入口（?token=<idToken>）
	DrComVTokenLoginPath = "/Self/login/vTokenLogin"
	// DrComDashboardPath Dr.COM 首页（账户状态 SSR）
	DrComDashboardPath = "/Self/dashboard"
)
