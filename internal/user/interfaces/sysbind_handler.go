package interfaces

import (
	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// ==================== POST /sys/bind ====================

// SysBindReq 绑定子系统请求（前端加密后传输）。
type SysBindReq struct {
	SysCode string `json:"sys_code" binding:"required"`
	Payload string `json:"payload" binding:"required"` // RSA 加密的 JSON: {account, password}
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
	// 解密前端加密的凭证
	account, password, err := credential.DecryptPayload(req.Payload)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "凭证解密失败"))
		return
	}
	binder := h.binder(req.SysCode)
	if binder == nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "不支持的子系统: "+req.SysCode))
		return
	}
	result, bindErr := binder.Bind(c.Request.Context(), userID, account, password)
	if bindErr != nil {
		response.FailWithError(c, bindErr)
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

func extractUserID(c *gin.Context) (string, bool) {
	userID := c.GetString("user_id")
	if userID == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeUnauthorized, "未登录"))
		return "", false
	}
	return userID, true
}
