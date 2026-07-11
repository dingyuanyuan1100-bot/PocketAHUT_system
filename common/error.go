// Package common 保留的共享工具包。
// 新代码应直接导入子包：pkg/apperror, pkg/response 等。
package common

import "github.com/domye/campus/pkg/apperror"

// ErrorCode — re-exported from pkg/apperror
type ErrorCode = apperror.ErrorCode

const (
	ErrCodeBadRequest       = apperror.ErrCodeBadRequest
	ErrCodeUnauthorized     = apperror.ErrCodeUnauthorized
	ErrCodeForbidden        = apperror.ErrCodeForbidden
	ErrCodeNotFound         = apperror.ErrCodeNotFound
	ErrCodeRateLimited      = apperror.ErrCodeRateLimited
	ErrCodeInternal         = apperror.ErrCodeInternal
	ErrCodeInvalidParam     = apperror.ErrCodeInvalidParam
	ErrCodeMissingParam     = apperror.ErrCodeMissingParam
	ErrCodeInvalidUserID    = apperror.ErrCodeInvalidUserID
	ErrCodeTokenExpired     = apperror.ErrCodeTokenExpired
	ErrCodeTokenInvalid     = apperror.ErrCodeTokenInvalid
	ErrCodeLoginFailed      = apperror.ErrCodeLoginFailed
	ErrCodeNotBound         = apperror.ErrCodeNotBound
	ErrCodeBindFailed       = apperror.ErrCodeBindFailed
	ErrCodeAlreadyBound     = apperror.ErrCodeAlreadyBound
	ErrCodeUpstreamError    = apperror.ErrCodeUpstreamError
	ErrCodeUpstreamTimeout  = apperror.ErrCodeUpstreamTimeout
	ErrCodeVerifyCodeInvalid = apperror.ErrCodeVerifyCodeInvalid
	ErrCodeVerifyCodeExpired = apperror.ErrCodeVerifyCodeExpired
	ErrCodeSendTooFrequent  = apperror.ErrCodeSendTooFrequent
	ErrCodeDBError          = apperror.ErrCodeDBError
	ErrCodeDuplicateKey     = apperror.ErrCodeDuplicateKey
)

type AppError = apperror.AppError

func NewAppError(code ErrorCode, message string) *AppError {
	return apperror.NewAppError(code, message)
}

func WrapAppError(code ErrorCode, message string, cause error) *AppError {
	return apperror.WrapAppError(code, message, cause)
}

func CodeToHttpStatus(code ErrorCode) int {
	return apperror.CodeToHttpStatus(code)
}

type PaginatedRows = apperror.PaginatedRows
