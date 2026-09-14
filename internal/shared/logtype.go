package shared

// 操作日志类型：error 分类投影到 operation_logs.type 的数值命名空间。
//
// 该命名空间与 OpType（1-8）共用同一列：OpType 表示「哪个子系统」，10-18 表示
// 「哪类错误」。两者必须互不重叠，新增错误分类时在此处追加。
// 归属：日志记录域（与本包的 OpType/LoginType 同属一处），不要放回 pkg/constants。
const (
	LogTypeMonitorError    = 10 // 监控识别的 HTTP 4xx/5xx 错误（未分类兜底）
	LogTypeAuthError       = 11 // 认证/授权错误（UNAUTHORIZED, TOKEN_EXPIRED, TOKEN_INVALID, LOGIN_FAILED, FORBIDDEN）
	LogTypeParamError      = 12 // 参数校验错误（INVALID_PARAM, MISSING_PARAM, BAD_REQUEST, INVALID_USER_ID）
	LogTypeNotFoundError   = 13 // 资源不存在（NOT_FOUND）
	LogTypeRateLimitError  = 14 // 限流/频率限制（RATE_LIMITED, SEND_TOO_FREQUENT）
	LogTypeBindError       = 15 // 绑定相关错误（NOT_BOUND, BIND_FAILED, ALREADY_BOUND）
	LogTypeVerifyCodeError = 16 // 验证码错误（VERIFY_CODE_INVALID, VERIFY_CODE_EXPIRED）
	LogTypeUpstreamError   = 17 // 上游服务错误（UPSTREAM_ERROR, UPSTREAM_TIMEOUT, UPSTREAM_EFFECT_UNKNOWN, UPSTREAM_PARTIAL_RESULT）
	LogTypeInternalError   = 18 // 内部/DB错误（INTERNAL_ERROR, DB_ERROR, DUPLICATE_KEY）
)
