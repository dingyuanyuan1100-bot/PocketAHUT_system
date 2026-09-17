// Package client 的上游 HTTP 契约常量。
//
// 归属规则：与某个上游系统的 HTTP 交互形态（base URL、登录路径、会话 cookie 名、
// 伪装 UA、上游公钥）属于 HTTP 适配层，统一放在本包——不要放回 pkg/constants。
// pkg/constants 只保留应用级身份信息（版本/名称/上下文字段名）与日志类型命名空间。
package client

// UA 出站请求的统一伪装 User-Agent（移动端微信浏览器）。
// 上游会按 UA 决定返回移动端页面/接口，改动会影响所有上游客户端的解析结果。
const UA = "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.0.0 Mobile Safari/537.36 MicroMessenger/8.0.38.2401(0x28002658) ProcessChannel/tools WeChat/arm64 Weixin NetType/WIFI Language/zh_CN ABI/arm64"

// ---------- 晚寝系统 ----------

const (
	// DormBaseURL 晚寝系统基础地址
	DormBaseURL = "https://xskq.ahut.edu.cn"
	// DormAPILogURL 晚寝签到前的上游 API 日志上报地址
	DormAPILogURL = DormBaseURL + "/api/flySource-base/apiLog/save?menuTitle=%E6%99%9A%E5%AF%9D%E7%AD%BE%E5%88%B0"
)

// ---------- 教务系统 ----------

const (
	// JwxtBaseURL 教务系统基础地址
	JwxtBaseURL = "http://jwxt.ahut.edu.cn/jsxsd"
	// JwxtLoginURL 教务系统登录地址
	JwxtLoginURL = JwxtBaseURL + "/xk/LoginToXk"
	// JwxtCookieSession 教务系统会话 cookie 名（上游响应 cookie 与凭证缓存 key 共用）
	JwxtCookieSession = "JSESSIONID"
)

// ---------- 统一认证（CAS） ----------

const (
	// CasLoginURL 统一身份认证 CAS 登录页地址（直连，不经 VPN 代理）。
	CasLoginURL = "https://cas.paas.ahut.edu.cn/cas/login"
)

// ---------- 电费系统 ----------

const (
	// ElectricityBaseURL 电费系统基础地址
	ElectricityBaseURL = "https://pay.ahut.edu.cn"
	// ElectricitySSOPath 电费系统 CAS 免密入口：携带 X-Id-Token 换取 EF.* 会话 cookie。
	ElectricitySSOPath = "/sso/cas/"
	// ElectricitySSORedirect 免密成功后回跳的业务路径（上游要求，后端不解析其内容）。
	ElectricitySSORedirect = "/Home/NavMenu/"
	// ElectricityIDTokenParam idToken 的 URL 参数名，与 superapp 服务配置的 tokenAccept 一致。
	ElectricityIDTokenParam = "X-Id-Token"
	// ElectricitySessionCookie 免密成功后上游下发的会话 cookie 名，用于判定登录是否成功。
	ElectricitySessionCookie = "EF.SessionId"
)
