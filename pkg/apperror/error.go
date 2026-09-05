// Package apperror 提供强类型的应用层错误码和错误类型。
//
// 贯穿 Service → Controller 层，携带机器可读 Code 和用户可读 Message。
package apperror

import (
	"net/http"

	"github.com/domye/campus/pkg/operationoutcome"
)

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
	ErrCodeUpstreamError         ErrorCode = "UPSTREAM_ERROR"
	ErrCodeUpstreamTimeout       ErrorCode = "UPSTREAM_TIMEOUT"
	ErrCodeUpstreamEffectUnknown ErrorCode = "UPSTREAM_EFFECT_UNKNOWN"
	ErrCodeUpstreamPartialResult ErrorCode = "UPSTREAM_PARTIAL_RESULT"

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

// ErrorClass is the stable operational classification for an ErrorCode.
// It deliberately does not encode retryability or external-effect certainty:
// those depend on the concrete operation and transport outcome, not only on a
// response code.
type ErrorClass string

const (
	ErrorClassAuth       ErrorClass = "auth"
	ErrorClassParam      ErrorClass = "param"
	ErrorClassNotFound   ErrorClass = "not_found"
	ErrorClassRateLimit  ErrorClass = "rate_limit"
	ErrorClassBind       ErrorClass = "bind"
	ErrorClassVerifyCode ErrorClass = "verify_code"
	ErrorClassUpstream   ErrorClass = "upstream"
	ErrorClassInternal   ErrorClass = "internal"
	ErrorClassMonitor    ErrorClass = "monitor"
)

// ErrorSemantics is the single machine-readable transport/operational contract
// for one ErrorCode. Keep operation-dependent retry/effect semantics elsewhere.
type ErrorSemantics struct {
	HTTPStatus int
	Class      ErrorClass
}

var errorCatalog = map[ErrorCode]ErrorSemantics{
	ErrCodeBadRequest:            {HTTPStatus: http.StatusBadRequest, Class: ErrorClassParam},
	ErrCodeUnauthorized:          {HTTPStatus: http.StatusUnauthorized, Class: ErrorClassAuth},
	ErrCodeForbidden:             {HTTPStatus: http.StatusForbidden, Class: ErrorClassAuth},
	ErrCodeNotFound:              {HTTPStatus: http.StatusNotFound, Class: ErrorClassNotFound},
	ErrCodeRateLimited:           {HTTPStatus: http.StatusTooManyRequests, Class: ErrorClassRateLimit},
	ErrCodeInternal:              {HTTPStatus: http.StatusInternalServerError, Class: ErrorClassInternal},
	ErrCodeInvalidParam:          {HTTPStatus: http.StatusBadRequest, Class: ErrorClassParam},
	ErrCodeMissingParam:          {HTTPStatus: http.StatusBadRequest, Class: ErrorClassParam},
	ErrCodeInvalidUserID:         {HTTPStatus: http.StatusBadRequest, Class: ErrorClassParam},
	ErrCodeTokenExpired:          {HTTPStatus: http.StatusUnauthorized, Class: ErrorClassAuth},
	ErrCodeTokenInvalid:          {HTTPStatus: http.StatusUnauthorized, Class: ErrorClassAuth},
	ErrCodeLoginFailed:           {HTTPStatus: http.StatusBadRequest, Class: ErrorClassAuth},
	ErrCodeNotBound:              {HTTPStatus: http.StatusBadRequest, Class: ErrorClassBind},
	ErrCodeBindFailed:            {HTTPStatus: http.StatusBadRequest, Class: ErrorClassBind},
	ErrCodeAlreadyBound:          {HTTPStatus: http.StatusBadRequest, Class: ErrorClassBind},
	ErrCodeUpstreamError:         {HTTPStatus: http.StatusInternalServerError, Class: ErrorClassUpstream},
	ErrCodeUpstreamTimeout:       {HTTPStatus: http.StatusInternalServerError, Class: ErrorClassUpstream},
	ErrCodeUpstreamEffectUnknown: {HTTPStatus: http.StatusBadGateway, Class: ErrorClassUpstream},
	ErrCodeUpstreamPartialResult: {HTTPStatus: http.StatusBadGateway, Class: ErrorClassUpstream},
	ErrCodeVerifyCodeInvalid:     {HTTPStatus: http.StatusBadRequest, Class: ErrorClassVerifyCode},
	ErrCodeVerifyCodeExpired:     {HTTPStatus: http.StatusBadRequest, Class: ErrorClassVerifyCode},
	ErrCodeSendTooFrequent:       {HTTPStatus: http.StatusTooManyRequests, Class: ErrorClassRateLimit},
	ErrCodeCaptchaRequired:       {HTTPStatus: http.StatusBadRequest, Class: ErrorClassMonitor},
	ErrCodeDBError:               {HTTPStatus: http.StatusInternalServerError, Class: ErrorClassInternal},
	ErrCodeDuplicateKey:          {HTTPStatus: http.StatusBadRequest, Class: ErrorClassInternal},
}

// AllErrorCodes is the exhaustive declared ErrorCode set. Tests compare it to
// the catalog so new codes cannot silently fall through to a default semantic.
func AllErrorCodes() []ErrorCode {
	return []ErrorCode{
		ErrCodeBadRequest,
		ErrCodeUnauthorized,
		ErrCodeForbidden,
		ErrCodeNotFound,
		ErrCodeRateLimited,
		ErrCodeInternal,
		ErrCodeInvalidParam,
		ErrCodeMissingParam,
		ErrCodeInvalidUserID,
		ErrCodeTokenExpired,
		ErrCodeTokenInvalid,
		ErrCodeLoginFailed,
		ErrCodeNotBound,
		ErrCodeBindFailed,
		ErrCodeAlreadyBound,
		ErrCodeUpstreamError,
		ErrCodeUpstreamTimeout,
		ErrCodeUpstreamEffectUnknown,
		ErrCodeUpstreamPartialResult,
		ErrCodeVerifyCodeInvalid,
		ErrCodeVerifyCodeExpired,
		ErrCodeSendTooFrequent,
		ErrCodeCaptchaRequired,
		ErrCodeDBError,
		ErrCodeDuplicateKey,
	}
}

// Semantics returns the catalog entry for a known ErrorCode. Unknown codes fail
// closed to INTERNAL_ERROR semantics and ok=false so callers/tests can detect
// the missing declaration rather than treating it as a valid business code.
func Semantics(code ErrorCode) (sem ErrorSemantics, ok bool) {
	sem, ok = errorCatalog[code]
	if ok {
		return sem, true
	}
	return errorCatalog[ErrCodeInternal], false
}

// Classify returns the operational class for a known code. Unknown values map
// to internal, preserving the previous monitoring fallback without duplicating
// code lists in middleware.
func Classify(code ErrorCode) ErrorClass {
	sem, ok := Semantics(code)
	if !ok {
		return ErrorClassMonitor
	}
	return sem.Class
}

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

// WrapUpstreamOutcome preserves ordinary upstream failures while promoting a
// typed effect-unknown outcome to a distinct machine-readable error. The fixed
// suffix tells clients not to blindly repeat a potentially applied mutation.
func WrapUpstreamOutcome(message string, cause error) *AppError {
	if operationoutcome.IsEffectUnknown(cause) {
		return WrapAppError(
			ErrCodeUpstreamEffectUnknown,
			message+"；上游可能已处理该操作，请先确认实际状态，勿直接重复提交",
			cause,
		)
	}
	return WrapAppError(ErrCodeUpstreamError, message, cause)
}

// AsAppError 将 error 转为 *AppError；非 AppError 统一包装为 Internal（供强类型返回处安全转换）。
func AsAppError(err error) *AppError {
	if appErr, ok := err.(*AppError); ok {
		return appErr
	}
	return WrapAppError(ErrCodeInternal, "内部错误", err)
}

// HTTPStatusToErrorCode 将 HTTP 状态码回退映射为通用业务错误码。
// 供 response 包与 middleware 在缺少显式业务错误码时共享使用。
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

// CodeToHttpStatus 将业务错误码映射为 HTTP 状态码。
func CodeToHttpStatus(code ErrorCode) int {
	sem, _ := Semantics(code)
	return sem.HTTPStatus
}
