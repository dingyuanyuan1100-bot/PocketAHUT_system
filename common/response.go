package common

import (
	"net/http"

	"github.com/domye/campus/types"
	"github.com/gin-gonic/gin"
)

// 统一返回结构体
type Response struct {
	Code      int    `json:"code"`                // 业务状态码
	ErrorCode string `json:"errorCode,omitempty"` // 机器可读错误码（前端按此做精确分支）
	Message   string `json:"message"`             // 提示信息
	Data      any    `json:"data,omitempty"`      // 返回数据
}

// Success 成功返回
func Success(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "success",
		Data:    data,
	})
}

// Fail 失败返回（自定义 code + message，保持向后兼容）
// 同时设置 errorCode 兜底，确保前端可以区分错误类型。
func Fail(c *gin.Context, code int, message string) {
	c.JSON(http.StatusOK, Response{
		Code:      code,
		ErrorCode: errorCodeFromHTTP(code),
		Message:   message,
	})
}

// errorCodeFromHTTP 根据业务/HTTP code 映射到 ErrorCode 字符串
func errorCodeFromHTTP(code int) string {
	switch code {
	case 400:
		return "BAD_REQUEST"
	case 401:
		return "UNAUTHORIZED"
	case 403:
		return "FORBIDDEN"
	case 404:
		return "NOT_FOUND"
	case 429:
		return "RATE_LIMITED"
	default:
		return "INTERNAL_ERROR"
	}
}

// FailWithError 从 AppError 构建响应（新的统一错误返回方式）
//
// 同时设置正确的 HTTP 状态码（不再总是 200），并在响应体中携带 errorCode
// 供前端按错误类型做差异化处理。
func FailWithError(c *gin.Context, appErr *types.AppError) {
	c.JSON(appErr.HttpStatus, Response{
		Code:      appErr.HttpStatus,
		ErrorCode: string(appErr.Code),
		Message:   appErr.Message,
	})
	c.Abort()
}

// FailWithErrorData 返回带结构化上下文的业务错误，例如校外定位时可选择的校门。
func FailWithErrorData(c *gin.Context, appErr *types.AppError, data any) {
	c.JSON(appErr.HttpStatus, Response{
		Code: appErr.HttpStatus, ErrorCode: string(appErr.Code), Message: appErr.Message, Data: data,
	})
	c.Abort()
}

// FailUnauthorized 未授权（返回 HTTP 401）
func FailUnauthorized(c *gin.Context, message string) {
	FailWithError(c, types.NewAppError(types.ErrCodeUnauthorized, message))
}
