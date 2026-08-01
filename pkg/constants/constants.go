// Package constants 提供跨模块共享的应用配置常量。
package constants

// contextKey 是一种自定义上下文键类型，用于避免冲突
type contextKey string

// RequestIdContextKey 上下文中的请求ID键
var RequestIdContextKey contextKey = "request-id"

// ContextKeyErrorDetail 监控错误采集的完整错误详情（含 Cause），由 response.FailWithError 写入
var ContextKeyErrorDetail contextKey = "monitor_error_detail"

// ContextKeyErrorCode 监控错误采集的错误码，由 response.FailWithError 写入
var ContextKeyErrorCode contextKey = "monitor_error_code"

const (
	RequestIdKey         = "X-Oneapi-Request-Id"
	UpstreamRequestIdKey = "X-Upstream-Request-Id"
)

const (
	CONFIG_VERSION = "1.1.0"
	APP_VERSION    = "2.0.2"
	SYSTEM_NAME    = "Pocket AHUT"
)

// 操作日志类型（与 shared.OpType + logTypeSystem 共用命名空间）
const (
	LogTypeMonitorError     = 10 // 监控识别的 HTTP 4xx/5xx 错误（未分类兜底）
	LogTypeAuthError        = 11 // 认证/授权错误（UNAUTHORIZED, TOKEN_EXPIRED, TOKEN_INVALID, LOGIN_FAILED, FORBIDDEN）
	LogTypeParamError       = 12 // 参数校验错误（INVALID_PARAM, MISSING_PARAM, BAD_REQUEST, INVALID_USER_ID）
	LogTypeNotFoundError    = 13 // 资源不存在（NOT_FOUND）
	LogTypeRateLimitError   = 14 // 限流/频率限制（RATE_LIMITED, SEND_TOO_FREQUENT）
	LogTypeBindError        = 15 // 绑定相关错误（NOT_BOUND, BIND_FAILED, ALREADY_BOUND）
	LogTypeVerifyCodeError  = 16 // 验证码错误（VERIFY_CODE_INVALID, VERIFY_CODE_EXPIRED）
	LogTypeUpstreamError    = 17 // 上游服务错误（UPSTREAM_ERROR, UPSTREAM_TIMEOUT）
	LogTypeInternalError    = 18 // 内部/DB错误（INTERNAL_ERROR, DB_ERROR, DUPLICATE_KEY）
)

// SyncFrequency 默认同步频率（秒），可根据需求调整
var SyncFrequency int = 60

const (
	// DormSysCode 晚寝系统代码
	DormSysCode = "dorm"
	// DormBaseURL 晚寝系统基础地址
	DormBaseURL = "https://xskq.ahut.edu.cn"
	// DormLoginURL 晚寝系统登录地址
	DormLoginURL = DormBaseURL + "/api/flySource-auth/oauth/token"
	// DormBasicAuth 固定 Basic 认证头
	DormBasicAuth = "Basic Zmx5c291cmNlX3dpc2VfYXBwOkRBNzg4YXNkVURqbmFzZF9mbHlzb3VyY2VfZHNkYWREQUlVaXV3cWU="
	// DormApiLogURL API日志地址
	DormApiLogURL = DormBaseURL + "/api/flySource-base/apiLog/save?menuTitle=%E6%99%9A%E5%AE%BF%E7%AD%BE%E5%88%B0"
)

const (
	// JwxtSysCode 教务系统代码
	JwxtSysCode = "jwxt"
	// JwxtBaseURL 教务系统基础地址
	JwxtBaseURL = "http://jwxt.ahut.edu.cn/jsxsd"
	// JwxtLoginURL 教务系统登录地址
	JwxtLoginURL = JwxtBaseURL + "/xk/LoginToXk"
)

const (
	// JwxtGradeQueryTimeoutSeconds 教务成绩查询超时(秒)，调度器执行时使用
	JwxtGradeQueryTimeoutSeconds = 30
)

const (
	// VpnCasSysCode VPN 网关系统代码
	VpnCasSysCode = "vpncas"
)

const (
	// ChaoxingSysCode 学习通系统代码
	ChaoxingSysCode = "chaoxing"
)

const UA = "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.0.0 Mobile Safari/537.36 MicroMessenger/8.0.38.2401(0x28002658) ProcessChannel/tools WeChat/arm64 Weixin NetType/WIFI Language/zh_CN ABI/arm64"

const (
	// ElectricitySysCode 电费系统代码
	ElectricitySysCode = "electricity"
	// ElectricityBaseURL 电费系统基础地址
	ElectricityBaseURL = "https://pay.ahut.edu.cn"
	// ElectricityLoginURL 电费系统登录地址
	ElectricityLoginURL = ElectricityBaseURL + "/Account/LoginService"
	// ElectricityVerifyCodeURL 电费系统验证码地址
	ElectricityVerifyCodeURL = ElectricityBaseURL + "/Account/VerifyCode"
)

// ElectricityRSAPublicKey 电费系统RSA公钥
var ElectricityRSAPublicKey = `MIIBITANBgkqhkiG9w0BAQEFAAOCAQ4AMIIBCQKCAQBwpjFh5e65q6X/L3aRYGLsD2+jvGlzcQ/gwyeZSx/vvbLKf/OcqoUxWst6I8FVfChflFKrWpz2K9GWTeE+be1FSD83abG0TXE6xL7UX6+gbkU+1KfcbZjI8KOx4NJkY2+NG8CQ0g/MrEnYs1lA2j5b84byjPrLycoDg5Ia6yIpad5xFmRLJkwCZB4HdhvpPxDvrR6QtIhz5Q0qM2dSdXeMO11FidTZ9C3bARZ+CqysBTr77Z2NaOhUwSBvvZt/jpbkErSe9Fbv5efH7mVK+w9qPU/zYkUHKFzd1LVlbm1UQMeKCLwHtMyxMHugiOORT7J1hCFeVfU1/UlmSdEFNFK/AgMBAAE=`
