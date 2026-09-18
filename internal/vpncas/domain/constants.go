package domain

// VPN 网关与内部系统常量（避免魔法字符串散落）
const (
	// VpnCasBaseURL VPN 网关基础地址（唯一数据源）
	VpnCasBaseURL = "https://vpncas.ahut.edu.cn"
	// VpnUpstreamIPDefault 默认 VPN 上游 IP（wrdvpn_upstream_ip cookie 兜底值）
	VpnUpstreamIPDefault = "10.83.0.3"
	// JwxtHost jwxt 教务系统内部域名
	JwxtHost = "jwxt.ahut.edu.cn"
	// JwxtScheme jwxt 内部协议（VPN 网关按 http 发布）
	JwxtScheme = "http"
	// SsoServicePath jwxt SSO service 参数（CAS 登录成功后的回跳地址）
	SsoServicePath = "http://jwxt.ahut.edu.cn/jsxsd/sso.jsp"
	// SuperAppService 智慧校园登录地址（CAS service 参数，用于签发 ticket 换取 idToken）
	SuperAppService = "https://superapp.paas.ahut.edu.cn/page/index/index"
	// SuperAppPageService 超级 App H5 页面服务地址（CAS service 参数），
	// wise 与电费免密共用同一已验证接入的 service。
	SuperAppPageService = "https://superapp.paas.ahut.edu.cn/pages/tab/index/index"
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

	// DpaiHost 安工小智（dpai，Dify 私有 App API）内部域名
	DpaiHost = "dpai.ahut.edu.cn"

	// DrComHost 校园网自助服务（Dr.COM）内部域名
	DrComHost = "zzportalapp.ahut.edu.cn"
	// DrComScheme Dr.COM 内部协议
	DrComScheme = "https"
	// DrComVTokenLoginPath Dr.COM token 自动登录入口（?token=<idToken>）
	DrComVTokenLoginPath = "/Self/login/vTokenLogin"
)
