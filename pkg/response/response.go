// Package response 提供统一的 HTTP JSON 响应格式。
//
// 所有 HTTP Handler 必须通过此包返回数据，确保前端能按统一格式解析。
package response

import (
	"errors"
	"net/http"

	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/constants"
	"github.com/gin-gonic/gin"
)

// Response 统一返回结构体
type Response struct {
	Code        int      `json:"code"`                // 业务状态码
	ErrorCode   string   `json:"errorCode,omitempty"` // 机器可读错误码
	Message     string   `json:"message"`             // 提示信息
	Data        any      `json:"data,omitempty"`      // 返回数据
	CredsCached []string `json:"_credsCached,omitempty"` // 后端已缓存的子系统凭证列表
}

// Success 成功返回
func Success(c *gin.Context, data any) {
	resp := Response{
		Code:    200,
		Message: "success",
		Data:    data,
	}
	// 回吐本次送达的 sysCodes：前端据此在 TTL 内跳过重发（同名 _credsCached）。
	// 语义是“后端已收到凭证”，不代表已签出子系统 session——后者失效时
	// 后端返回 NOT_BOUND / SESSION_EXHAUSTED，前端回落为强制重发。
	if sentCodes, _ := c.Get(string(constants.ContextKeySentSysCodes)); sentCodes != nil {
		if codes, ok := sentCodes.([]string); ok && len(codes) > 0 {
			resp.CredsCached = codes
		}
	}
	c.JSON(http.StatusOK, resp)
}

// failWithError 从 AppError 构建响应；data 非 nil 时附加结构化上下文（例如校外定位时可选择的校门）。
// 支持并发调用（gin.Context 非并发共享）。
func failWithError(c *gin.Context, appErr *apperror.AppError, data any) {
	// 检查 Cause 链中是否有 NOT_BOUND / UNAUTHORIZED（认证错误不应被外层包装覆盖）
	if root := findAuthError(appErr); root != nil {
		appErr = root
	}
	c.Set(string(constants.ContextKeyErrorDetail), appErr.Error())
	c.Set(string(constants.ContextKeyErrorCode), string(appErr.Code))
	c.JSON(appErr.HTTPStatus, Response{
		Code:      appErr.HTTPStatus,
		ErrorCode: string(appErr.Code),
		Message:   appErr.Message,
		Data:      data,
	})
	c.Abort()
}

// FailWithError 从 AppError 构建响应
func FailWithError(c *gin.Context, appErr *apperror.AppError) {
	failWithError(c, appErr, nil)
}

// FailWithErrorData 返回带结构化上下文的业务错误，例如校外定位时可选择的校门。
func FailWithErrorData(c *gin.Context, appErr *apperror.AppError, data any) {
	failWithError(c, appErr, data)
}

// FailUnauthorized 未授权（返回 HTTP 401）
func FailUnauthorized(c *gin.Context, message string) {
	FailWithError(c, apperror.NewAppError(apperror.ErrCodeUnauthorized, message))
}

// FailUpstream 统一处理上游服务调用失败响应：
func FailUpstream(c *gin.Context, err error, fallbackMsg string) {
	FailUpstreamData(c, err, nil, fallbackMsg)
}

// FailUpstreamData 是 FailUpstream 的带数据版本：上游部分失败时把已获得的结构化结果
// 一并返回，供前端在提示的同时渲染可得数据。data 为 nil 时与 FailUpstream 等价。
//
// 注意：调用方须传无类型 nil 才能省略 data 字段，typed-nil（如 nil 切片）会被序列化为 null。
func FailUpstreamData(c *gin.Context, err error, data any, fallbackMsg string) {
	if appErr, ok := errors.AsType[*apperror.AppError](err); ok {
		// 检查 Cause 链中是否有 NOT_BOUND / UNAUTHORIZED（认证错误不应被 UPSTREAM_ERROR 覆盖）
		if root := findAuthError(appErr); root != nil {
			failWithError(c, root, data)
			return
		}
		failWithError(c, appErr, data)
		return
	}
	failWithError(c, apperror.WrapUpstreamOutcome(fallbackMsg, err), data)
}

// findAuthError 在 AppError 的 Cause 链中查找认证/绑定相关错误。
func findAuthError(err *apperror.AppError) *apperror.AppError {
	var inner *apperror.AppError
	if !errors.As(err.Cause, &inner) {
		return nil
	}
	if inner.Code == apperror.ErrCodeNotBound || inner.Code == apperror.ErrCodeUnauthorized {
		return inner
	}
	return findAuthError(inner)
}
