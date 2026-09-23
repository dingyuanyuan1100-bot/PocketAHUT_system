package interfaces

import (
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// ==================== POST /sys/bind ====================

// SysBindReq 绑定子系统请求。
type SysBindReq struct {
	SysCode  string `json:"sys_code" binding:"required"`
	Account  string `json:"account" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// SysBind 绑定子系统：验证登录 → 缓存 session → 前端存本地凭证。
func (h *Handler) SysBind(c *gin.Context) {
	userID, ok := extractUserID(c)
	if !ok {
		return
	}
	var req SysBindReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误"))
		return
	}
	binder := h.binder(req.SysCode)
	if binder == nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "不支持的子系统: "+req.SysCode))
		return
	}
	result, err := binder.Bind(c.Request.Context(), userID, req.Account, req.Password)
	if err != nil {
		response.FailWithError(c, err)
		return
	}
	response.Success(c, result)
}

// ==================== POST /sys/unbind ====================

// SysUnbindReq 解绑子系统请求。
type SysUnbindReq struct {
	SysCode string `json:"sys_code" binding:"required"`
}

// SysUnbind 解绑子系统：清 Redis 缓存（前端同时删本地凭证）。
func (h *Handler) SysUnbind(c *gin.Context) {
	userID, ok := extractUserID(c)
	if !ok {
		return
	}
	var req SysUnbindReq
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

// ==================== POST /sys/clear-cache ====================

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
	userID := c.GetString("user_id")
	if userID == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeUnauthorized, "未登录"))
		return "", false
	}
	return userID, true
}
