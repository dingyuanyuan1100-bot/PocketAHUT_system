package interfaces

import (
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// ClearSystemCacheReq 清除子系统缓存请求。
type ClearSystemCacheReq struct {
	SysCode string `json:"sys_code" binding:"required"`
}

// ClearSystemCache 清除指定子系统的 Redis 缓存（解绑时调用）。
func (h *Handler) ClearSystemCache(c *gin.Context) {
	userID, ok := extractUserID(c)
	if !ok {
		return
	}
	var req ClearSystemCacheReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误"))
		return
	}
	if err := h.svc.ClearSystemCache(c.Request.Context(), userID, req.SysCode); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInternal, "清除缓存失败"))
		return
	}
	response.Success(c, nil)
}

func extractUserID(c *gin.Context) (string, bool) {
	userID, exists := c.Get("userID")
	if !exists {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeUnauthorized, "未登录"))
		return "", false
	}
	id, ok := userID.(string)
	if !ok {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInternal, "用户ID类型错误"))
		return "", false
	}
	return id, true
}
