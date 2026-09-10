package httputil

import (
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// PathPositiveInt 从路径参数中解析正整数 ID，失败时自动返回错误响应。
// 返回 (id, ok)；ok=false 表示已写响应，调用方应直接 return。
func PathPositiveInt(c *gin.Context, param, errMsg string) (int, bool) {
	id := GetPathPositiveInt(c, param)
	if id <= 0 {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, errMsg))
		return 0, false
	}
	return id, true
}
