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

// ---------- 电费系统 ----------

const (
	// ElectricityBaseURL 电费系统基础地址
	ElectricityBaseURL = "https://pay.ahut.edu.cn"
	// electricityRSAPublicKeyPEM 电费系统 RSA 公钥（PKIX PEM）。
	// 与上游约定：登录密码先用该公钥加密再提交。
	electricityRSAPublicKeyPEM = "-----BEGIN PUBLIC KEY-----\n" +
		"MIIBITANBgkqhkiG9w0BAQEFAAOCAQ4AMIIBCQKCAQBwpjFh5e65q6X/L3aRYGLsD2+jvGlzcQ/gwyeZSx/vvbLKf/OcqoUxWst6I8FVfChflFKrWpz2K9GWTeE+be1FSD83abG0TXE6xL7UX6+gbkU+1KfcbZjI8KOx4NJkY2+NG8CQ0g/MrEnYs1lA2j5b84byjPrLycoDg5Ia6yIpad5xFmRLJkwCZB4HdhvpPxDvrR6QtIhz5Q0qM2dSdXeMO11FidTZ9C3bARZ+CqysBTr77Z2NaOhUwSBvvZt/jpbkErSe9Fbv5efH7mVK+w9qPU/zYkUHKFzd1LVlbm1UQMeKCLwHtMyxMHugiOORT7J1hCFeVfU1/UlmSdEFNFK/AgMBAAE=" +
		"\n-----END PUBLIC KEY-----"
)
