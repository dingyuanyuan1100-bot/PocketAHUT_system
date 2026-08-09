// Package apperror 提供强类型的应用层错误码和错误类型。
//
// 贯穿 Service → Controller 层，携带机器可读 Code 和用户可读 Message。
package apperror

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
	ErrCodeNotBound     ErrorCode = "NOT_BOUND"
	ErrCodeBindFailed   ErrorCode = "BIND_FAILED"
	ErrCodeAlreadyBound ErrorCode = "ALREADY_BOUND"

	// ---- 上游服务 ----
	ErrCodeUpstreamError   ErrorCode = "UPSTREAM_ERROR"
	ErrCodeUpstreamTimeout ErrorCode = "UPSTREAM_TIMEOUT"

	// ---- 邮箱验证 ----
	ErrCodeVerifyCodeInvalid ErrorCode = "VERIFY_CODE_INVALID"
	ErrCodeVerifyCodeExpired ErrorCode = "VERIFY_CODE_EXPIRED"
	ErrCodeSendTooFrequent   ErrorCode = "SEND_TOO_FREQUENT"

	// ---- 验证码 ----
	ErrCodeCaptchaRequired ErrorCode = "CAPTCHA_REQUIRED"

	// ---- 数据库 ----
	ErrCodeDBError      ErrorCode = "DB_ERROR"
	ErrCodeDuplicateKey ErrorCode = "DUPLICATE_KEY"
)

// AppError 强类型应用程序错误
type AppError struct {
	Code       ErrorCode `json:"errorCode"`
	Message    string    `json:"message"`
	HttpStatus int       `json:"-"`
	Cause      error     `json:"-"`
}

func (e *AppError) Error() string {
	if e.Cause != nil {
		return string(e.Code) + ": " + e.Message + " (cause: " + e.Cause.Error() + ")"
	}
	return string(e.Code) + ": " + e.Message
}

func (e *AppError) Unwrap() error { return e.Cause }

// NewAppError 创建 AppError，不包装原始错误
func NewAppError(code ErrorCode, message string) *AppError {
	return &AppError{Code: code, Message: message, HttpStatus: CodeToHttpStatus(code)}
}

// WrapAppError 创建 AppError，同时保留原始错误用于诊断
func WrapAppError(code ErrorCode, message string, cause error) *AppError {
	return &AppError{Code: code, Message: message, HttpStatus: CodeToHttpStatus(code), Cause: cause}
}

// AsAppError 将 error 转为 *AppError；非 AppError 统一包装为 Internal（供强类型返回处安全转换）。
func AsAppError(err error) *AppError {
	if appErr, ok := err.(*AppError); ok {
		return appErr
	}
	return WrapAppError(ErrCodeInternal, "内部错误", err)
}

// HTTPStatusToErrorCode 将 HTTP 状态码回退映射为通用业务错误码。
// 供 response 包与 middleware 在缺少显式业务错误码时共享使用，避免重复实现。
func HTTPStatusToErrorCode(status int) ErrorCode {
	switch status {
	case http.StatusBadRequest:
		return ErrCodeBadRequest
	case http.StatusUnauthorized:
		return ErrCodeUnauthorized
	case http.StatusForbidden:
		return ErrCodeForbidden
	case http.StatusNotFound:
		return ErrCodeNotFound
	case http.StatusTooManyRequests:
		return ErrCodeRateLimited
	default:
		return ErrCodeInternal
	}
}

// CodeToHttpStatus 将业务错误码映射为 HTTP 状态码
func CodeToHttpStatus(code ErrorCode) int {
	switch code {
	case ErrCodeBadRequest, ErrCodeInvalidParam, ErrCodeMissingParam, ErrCodeInvalidUserID:
		return http.StatusBadRequest
	case ErrCodeUnauthorized, ErrCodeTokenExpired, ErrCodeTokenInvalid:
		return http.StatusUnauthorized
	case ErrCodeForbidden:
		return http.StatusForbidden
	case ErrCodeNotFound:
		return http.StatusNotFound
	case ErrCodeRateLimited, ErrCodeSendTooFrequent:
		return http.StatusTooManyRequests
	case ErrCodeCaptchaRequired:
		return http.StatusBadRequest
	case ErrCodeNotBound, ErrCodeAlreadyBound, ErrCodeBindFailed, ErrCodeDuplicateKey:
		return http.StatusBadRequest
	case ErrCodeUpstreamError, ErrCodeUpstreamTimeout, ErrCodeDBError, ErrCodeInternal:
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}

// PaginatedRows 统一分页响应
// Deprecated: 请迁移至分页专用的 response 类型
type PaginatedRows struct {
	Total int64 `json:"total"`
	Rows  any   `json:"rows"`
}
