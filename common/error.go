package common

import "net/http"

// ErrorCode 业务错误码（字符串枚举，前端按此做精确分支）
type ErrorCode string

const (
	// ---- 通用 ----
	ErrCodeBadRequest   ErrorCode = "BAD_REQUEST"
	ErrCodeUnauthorized ErrorCode = "UNAUTHORIZED"
	ErrCodeForbidden    ErrorCode = "FORBIDDEN"
	ErrCodeNotFound     ErrorCode = "NOT_FOUND"
	ErrCodeRateLimited  ErrorCode = "RATE_LIMITED"
	ErrCodeInternal     ErrorCode = "INTERNAL_ERROR"

	// ---- 参数校验 ----
	ErrCodeInvalidParam  ErrorCode = "INVALID_PARAM"
	ErrCodeMissingParam  ErrorCode = "MISSING_PARAM"
	ErrCodeInvalidUserID ErrorCode = "INVALID_USER_ID"

	// ---- 认证/授权 ----
	ErrCodeTokenExpired ErrorCode = "TOKEN_EXPIRED"
	ErrCodeTokenInvalid ErrorCode = "TOKEN_INVALID"
	ErrCodeLoginFailed  ErrorCode = "LOGIN_FAILED"

	// ---- 绑定 ----
	ErrCodeNotBound     ErrorCode = "NOT_BOUND" // 未绑定（宿舍/教务/VPN）
	ErrCodeBindFailed   ErrorCode = "BIND_FAILED"
	ErrCodeAlreadyBound ErrorCode = "ALREADY_BOUND"

	// ---- 上游服务 ----
	ErrCodeUpstreamError   ErrorCode = "UPSTREAM_ERROR" // 爬虫/代理请求失败
	ErrCodeUpstreamTimeout ErrorCode = "UPSTREAM_TIMEOUT"

	// ---- 邮箱验证 ----
	ErrCodeVerifyCodeInvalid ErrorCode = "VERIFY_CODE_INVALID"
	ErrCodeVerifyCodeExpired ErrorCode = "VERIFY_CODE_EXPIRED"
	ErrCodeSendTooFrequent   ErrorCode = "SEND_TOO_FREQUENT"

	// ---- 数据库 ----
	ErrCodeDBError      ErrorCode = "DB_ERROR"
	ErrCodeDuplicateKey ErrorCode = "DUPLICATE_KEY"

	// ---- 校园地图 ----
	ErrCodeOutsideCampus    ErrorCode = "OUTSIDE_CAMPUS"
	ErrCodeNoNearbyRoute    ErrorCode = "NO_NEARBY_ROUTE"
	ErrCodeRouteUnavailable ErrorCode = "ROUTE_UNAVAILABLE"
	ErrCodeInvalidEndpoint  ErrorCode = "INVALID_ENDPOINT"
)

// AppError 强类型应用程序错误
//
// 贯穿 Service → Controller 层，携带机器可读 Code 和用户可读 Message。
// Cause 仅用于日志诊断，绝不暴露给前端。
type AppError struct {
	Code       ErrorCode `json:"errorCode"` // 前端可精确匹配的错误码
	Message    string    `json:"message"`   // 用户可读错误信息
	HttpStatus int       `json:"-"`         // HTTP 状态码（实际返回）
	Cause      error     `json:"-"`         // 原始错误（日志用）
}

func (e *AppError) Error() string {
	if e.Cause != nil {
		return string(e.Code) + ": " + e.Message + " (cause: " + e.Cause.Error() + ")"
	}
	return string(e.Code) + ": " + e.Message
}

func (e *AppError) Unwrap() error { return e.Cause }

// ---- 工厂函数 ----

// NewAppError 创建 AppError，不包装原始错误
func NewAppError(code ErrorCode, message string) *AppError {
	return &AppError{Code: code, Message: message, HttpStatus: CodeToHttpStatus(code)}
}

// WrapAppError 创建 AppError，同时保留原始错误用于诊断
func WrapAppError(code ErrorCode, message string, cause error) *AppError {
	return &AppError{Code: code, Message: message, HttpStatus: CodeToHttpStatus(code), Cause: cause}
}

// CodeToHttpStatus 将业务错误码映射为 HTTP 状态码
func CodeToHttpStatus(code ErrorCode) int {
	switch code {
	case ErrCodeBadRequest, ErrCodeInvalidParam, ErrCodeMissingParam, ErrCodeInvalidUserID,
		ErrCodeOutsideCampus, ErrCodeNoNearbyRoute, ErrCodeInvalidEndpoint:
		return http.StatusBadRequest
	case ErrCodeUnauthorized, ErrCodeTokenExpired, ErrCodeTokenInvalid:
		return http.StatusUnauthorized
	case ErrCodeForbidden:
		return http.StatusForbidden
	case ErrCodeNotFound:
		return http.StatusNotFound
	case ErrCodeRateLimited, ErrCodeSendTooFrequent:
		return http.StatusTooManyRequests
	case ErrCodeNotBound, ErrCodeAlreadyBound, ErrCodeBindFailed, ErrCodeDuplicateKey:
		return http.StatusBadRequest
	case ErrCodeUpstreamError, ErrCodeUpstreamTimeout, ErrCodeDBError, ErrCodeInternal, ErrCodeRouteUnavailable:
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}

// PaginatedRows 统一分页响应
type PaginatedRows struct {
	Total int64 `json:"total"`
	Rows  any   `json:"rows"`
}
