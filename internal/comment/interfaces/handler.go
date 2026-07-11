package interfaces

import (
	"strconv"

	"github.com/domye/campus/internal/comment/application"
	"github.com/domye/campus/internal/shared"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
)

// Handler 评论 HTTP 处理器
type Handler struct {
	svc *application.Service
}

// NewHandler 创建评论处理器
func NewHandler(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}

type createRequest struct {
	Content string `json:"content" binding:"required"`
}

type approveRequest struct {
	Status int `json:"status" binding:"required"`
}

// Create 发表评论
func (h *Handler) Create(c *gin.Context) {
	windowID, err := strconv.Atoi(c.Param("id"))
	if err != nil || windowID <= 0 {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无效的窗口ID"))
		return
	}
	userID, err := middleware.GetUserIDInt(c)
	if err != nil || userID <= 0 {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeUnauthorized, "未登录"))
		return
	}
	var req createRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}
	comment, err := h.svc.Create(c.Request.Context(), windowID, userID, req.Content)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBadRequest, err.Error()))
		return
	}
	response.Success(c, comment)
}

// List 获取窗口评论列表
func (h *Handler) List(c *gin.Context) {
	windowID, err := strconv.Atoi(c.Param("id"))
	if err != nil || windowID <= 0 {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无效的窗口ID"))
		return
	}
	page := shared.GetPage(c)
	size := shared.GetSize(c)
	currentUserID, _ := middleware.GetUserIDInt(c)

	total, list, err := h.svc.ListByWindow(c.Request.Context(), windowID, page, size, currentUserID)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, map[string]any{"total": total, "rows": list})
}

// Delete 删除自己的评论
func (h *Handler) Delete(c *gin.Context) {
	commentID, err := strconv.Atoi(c.Param("commentId"))
	if err != nil || commentID <= 0 {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无效的评论ID"))
		return
	}
	userID, err := middleware.GetUserIDInt(c)
	if err != nil || userID <= 0 {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeUnauthorized, "未登录"))
		return
	}
	if err := h.svc.Delete(c.Request.Context(), commentID, userID); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBadRequest, err.Error()))
		return
	}
	response.Success(c, nil)
}

// AdminDelete 管理员删除评论
func (h *Handler) AdminDelete(c *gin.Context) {
	commentID, err := strconv.Atoi(c.Param("commentId"))
	if err != nil || commentID <= 0 {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无效的评论ID"))
		return
	}
	if err := h.svc.AdminDelete(c.Request.Context(), commentID); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBadRequest, err.Error()))
		return
	}
	response.Success(c, nil)
}

// AdminApprove 管理员审核评论
func (h *Handler) AdminApprove(c *gin.Context) {
	commentID, err := strconv.Atoi(c.Param("commentId"))
	if err != nil || commentID <= 0 {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无效的评论ID"))
		return
	}
	var req approveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}
	if err := h.svc.AdminApprove(c.Request.Context(), commentID, req.Status); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBadRequest, err.Error()))
		return
	}
	response.Success(c, nil)
}

// AdminList 管理员评论列表
func (h *Handler) AdminList(c *gin.Context) {
	page := shared.GetPage(c)
	size := shared.GetSize(c)
	status := c.Query("status")

	total, rows, err := h.svc.AdminList(c.Request.Context(), page, size, status)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, map[string]any{"total": total, "rows": rows})
}

// Random 随机获取已通过评论
func (h *Handler) Random(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "5"))
	list, err := h.svc.Random(c.Request.Context(), limit)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, list)
}
