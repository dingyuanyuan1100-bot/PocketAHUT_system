package httputil

import (
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// BindJSON 绑定 JSON 请求体，失败时写入统一的参数错误响应。
// 返回 false 表示已写响应，调用方应直接 return。
// 供各 domain Handler 复用，消除重复的绑定+错误响应样板。
func BindJSON(c *gin.Context, req any) bool {
	if err := c.ShouldBindJSON(req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return false
	}
	return true
}

// BindQuery 绑定查询参数，失败时写入统一的参数错误响应。
// 返回 false 表示已写响应，调用方应直接 return。
func BindQuery(c *gin.Context, req any) bool {
	if err := c.ShouldBindQuery(req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return false
	}
	return true
}
