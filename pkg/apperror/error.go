// Package apperror 提供强类型的应用层错误码和错误类型。
//
// 贯穿 Service → Controller 层，携带机器可读 Code 和用户可读 Message。
package apperror

import (
	"errors"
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
	ErrCodeUpstreamError            ErrorCode = "UPSTREAM_ERROR"
	ErrCodeUpstreamTimeout          ErrorCode = "UPSTREAM_TIMEOUT"
	ErrCodeUpstreamEffectUnknown    ErrorCode = "UPSTREAM_EFFECT_UNKNOWN"
	ErrCodeUpstreamPartialResult    ErrorCode = "UPSTREAM_PARTIAL_RESULT"
	ErrCodeUpstreamSessionExhausted ErrorCode = "UPSTREAM_SESSION_EXHAUSTED"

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
	ErrCodeBadRequest:               {HTTPStatus: http.StatusBadRequest, Class: ErrorClassParam},
	ErrCodeUnauthorized:             {HTTPStatus: http.StatusUnauthorized, Class: ErrorClassAuth},
	ErrCodeForbidden:                {HTTPStatus: http.StatusForbidden, Class: ErrorClassAuth},
	ErrCodeNotFound:                 {HTTPStatus: http.StatusNotFound, Class: ErrorClassNotFound},
	ErrCodeRateLimited:              {HTTPStatus: http.StatusTooManyRequests, Class: ErrorClassRateLimit},
	ErrCodeInternal:                 {HTTPStatus: http.StatusInternalServerError, Class: ErrorClassInternal},
	ErrCodeInvalidParam:             {HTTPStatus: http.StatusBadRequest, Class: ErrorClassParam},
	ErrCodeMissingParam:             {HTTPStatus: http.StatusBadRequest, Class: ErrorClassParam},
	ErrCodeInvalidUserID:            {HTTPStatus: http.StatusBadRequest, Class: ErrorClassParam},
	ErrCodeTokenExpired:             {HTTPStatus: http.StatusUnauthorized, Class: ErrorClassAuth},
	ErrCodeTokenInvalid:             {HTTPStatus: http.StatusUnauthorized, Class: ErrorClassAuth},
	ErrCodeLoginFailed:              {HTTPStatus: http.StatusBadRequest, Class: ErrorClassAuth},
	ErrCodeNotBound:                 {HTTPStatus: http.StatusBadRequest, Class: ErrorClassBind},
	ErrCodeBindFailed:               {HTTPStatus: http.StatusBadRequest, Class: ErrorClassBind},
	ErrCodeAlreadyBound:             {HTTPStatus: http.StatusBadRequest, Class: ErrorClassBind},
	ErrCodeUpstreamError:            {HTTPStatus: http.StatusInternalServerError, Class: ErrorClassUpstream},
	ErrCodeUpstreamTimeout:          {HTTPStatus: http.StatusInternalServerError, Class: ErrorClassUpstream},
	ErrCodeUpstreamEffectUnknown:    {HTTPStatus: http.StatusBadGateway, Class: ErrorClassUpstream},
	ErrCodeUpstreamPartialResult:    {HTTPStatus: http.StatusBadGateway, Class: ErrorClassUpstream},
	ErrCodeUpstreamSessionExhausted: {HTTPStatus: http.StatusUnauthorized, Class: ErrorClassUpstream},
	ErrCodeVerifyCodeInvalid:        {HTTPStatus: http.StatusBadRequest, Class: ErrorClassVerifyCode},
	ErrCodeVerifyCodeExpired:        {HTTPStatus: http.StatusBadRequest, Class: ErrorClassVerifyCode},
	ErrCodeSendTooFrequent:          {HTTPStatus: http.StatusTooManyRequests, Class: ErrorClassRateLimit},
	ErrCodeCaptchaRequired:          {HTTPStatus: http.StatusBadRequest, Class: ErrorClassMonitor},
	ErrCodeDBError:                  {HTTPStatus: http.StatusInternalServerError, Class: ErrorClassInternal},
	ErrCodeDuplicateKey:             {HTTPStatus: http.StatusBadRequest, Class: ErrorClassInternal},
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
	HTTPStatus int       `json:"-"`
	Cause      error     `json:"-"`
}

// Error 实现 error 接口。nil 接收者返回空串：typed-nil 的 *AppError 作为 error 传递时
// （例如成功回调返回 (*AppError)(nil)）不应在格式化过程中崩溃。
func (e *AppError) Error() string {
	if e == nil {
		return ""
	}
	if e.Cause != nil {
		return string(e.Code) + ": " + e.Message + " (cause: " + e.Cause.Error() + ")"
	}
	return string(e.Code) + ": " + e.Message
}

// Unwrap 暴露 cause。nil 接收者返回 nil，否则 errors.Is/As 遇到 typed-nil 会崩溃。
func (e *AppError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// NewAppError 创建 AppError，不包装原始错误
func NewAppError(code ErrorCode, message string) *AppError {
	return &AppError{Code: code, Message: message, HTTPStatus: CodeToHTTPStatus(code)}
}

// WrapAppError 创建 AppError，同时保留原始错误用于诊断
func WrapAppError(code ErrorCode, message string, cause error) *AppError {
	return &AppError{Code: code, Message: message, HTTPStatus: CodeToHTTPStatus(code), Cause: cause}
}

// RootCause 返回最内层的认证/绑定相关 AppError。
// 仅提取 NOT_BOUND / UNAUTHORIZED / UPSTREAM_SESSION_EXHAUSTED 等认证语义错误，
// 不透传普通业务错误（NOT_FOUND、UPSTREAM_ERROR 等）。
func (e *AppError) RootCause() *AppError {
	if e == nil {
		return nil
	}
	var inner *AppError
	if errors.As(e.Cause, &inner) {
		if inner.Code == ErrCodeNotBound || inner.Code == ErrCodeUnauthorized || inner.Code == ErrCodeUpstreamSessionExhausted {
			return inner.RootCause()
		}
	}
	return e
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

// SessionExhausted 会话过期重试耗尽后的统一错误产物（jwxt/dorm/vpncas 会话重试共用）。
//
// 刻意使用 UPSTREAM_SESSION_EXHAUSTED 而非 UNAUTHORIZED：后者是「App 登录态失效」的信号，
// 客户端会据此清空会话并登出；本错误只表示上游（教务/宿舍/VPN）会话失效，需要重新绑定。
//
// ponytail: 仍沿用 HTTP 401（保持既有 wire 行为），仅靠 errorCode 区分语义。
// 若将来有非本仓库客户端按状态码判断，需改为 409/502。
func SessionExhausted() *AppError {
	return NewAppError(ErrCodeUpstreamSessionExhausted, "登录凭证异常，请重新绑定教务系统")
}

// IsPartial 判断 err 是否携带「上游部分失败、结果可能不完整」标记。
// 能容忍不完整结果的调用方（如定时成绩邮件）据此继续使用已得数据，
// 而不是把部分成功当作整体失败丢弃。
func IsPartial(err error) bool {
	var appErr *AppError
	return errors.As(err, &appErr) && appErr.Code == ErrCodeUpstreamPartialResult
}

// AsAppError 将 error 转为 *AppError；非 AppError 统一包装为 Internal（供强类型返回处安全转换）。
func AsAppError(err error) *AppError {
	var appErr *AppError
	if errors.As(err, &appErr) {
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

// CodeToHTTPStatus 将业务错误码映射为 HTTP 状态码。
func CodeToHTTPStatus(code ErrorCode) int {
	sem, _ := Semantics(code)
	return sem.HTTPStatus
}
