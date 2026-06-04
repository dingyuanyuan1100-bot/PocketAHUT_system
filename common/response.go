package common

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// 统一返回结构体
type Response struct {
	Code    int    `json:"code"`           // 业务状态码
	Message string `json:"message"`        // 提示信息
	Data    any    `json:"data,omitempty"` // 返回数据
}

// Success 成功返回
func Success(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "success",
		Data:    data,
	})
}

// Fail 失败返回（自定义code + message）
func Fail(c *gin.Context, code int, message string) {
	c.JSON(http.StatusOK, Response{
		Code:    code,
		Message: message,
	})
}

// FailUnauthorized 未授权
func FailUnauthorized(c *gin.Context, message string) {
	Fail(c, 401, message)
}

// FailForbidden 禁止访问
func FailForbidden(c *gin.Context, message string) {
	Fail(c, 403, message)
}
