package controller

import (
	"strconv"

	"github.com/domye/campus/common"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/service"
	"github.com/domye/campus/types"
	"github.com/gin-gonic/gin"
)

type CommentHandler struct {
	svc *service.CommentService
}

func NewCommentHandler(svc *service.CommentService) *CommentHandler {
	return &CommentHandler{svc: svc}
}

type createCommentRequest struct {
	Content string `json:"content" binding:"required"`
}

type approveCommentRequest struct {
	Status int `json:"status" binding:"required"`
}

// Create 发表评论
func (h *CommentHandler) Create(c *gin.Context) {
	windowID, err := strconv.Atoi(c.Param("id"))
	if err != nil || windowID <= 0 {
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidParam, "无效的窗口ID"))
		return
	}
	userID, err := middleware.GetUserIDInt(c)
	if err != nil || userID <= 0 {
		common.FailWithError(c, types.NewAppError(types.ErrCodeUnauthorized, "未登录"))
		return
	}
	var req createCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}
	comment, err := h.svc.Create(c.Request.Context(), windowID, userID, req.Content)
	if err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeBadRequest, err.Error()))
		return
	}
	common.Success(c, comment)
}

// List 获取窗口评论列表
func (h *CommentHandler) List(c *gin.Context) {
	windowID, err := strconv.Atoi(c.Param("id"))
	if err != nil || windowID <= 0 {
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidParam, "无效的窗口ID"))
		return
	}
	page := getPage(c)
	size := getSize(c)
	currentUserID, _ := middleware.GetUserIDInt(c)

	total, list, err := h.svc.ListByWindow(c.Request.Context(), windowID, page, size, currentUserID)
	if err != nil {
		common.FailWithError(c, types.WrapAppError(types.ErrCodeDBError, err.Error(), err))
		return
	}
	common.Success(c, map[string]any{"total": total, "rows": list})
}

// Delete 删除自己的评论
func (h *CommentHandler) Delete(c *gin.Context) {
	commentID, err := strconv.Atoi(c.Param("commentId"))
	if err != nil || commentID <= 0 {
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidParam, "无效的评论ID"))
		return
	}
	userID, err := middleware.GetUserIDInt(c)
	if err != nil || userID <= 0 {
		common.FailWithError(c, types.NewAppError(types.ErrCodeUnauthorized, "未登录"))
		return
	}
	if err := h.svc.Delete(c.Request.Context(), commentID, userID); err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeBadRequest, err.Error()))
		return
	}
	common.Success(c, nil)
}

// AdminDelete 管理员删除评论
func (h *CommentHandler) AdminDelete(c *gin.Context) {
	commentID, err := strconv.Atoi(c.Param("commentId"))
	if err != nil || commentID <= 0 {
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidParam, "无效的评论ID"))
		return
	}
	if err := h.svc.AdminDelete(c.Request.Context(), commentID); err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeBadRequest, err.Error()))
		return
	}
	common.Success(c, nil)
}

// AdminApprove 管理员审核评论
func (h *CommentHandler) AdminApprove(c *gin.Context) {
	commentID, err := strconv.Atoi(c.Param("commentId"))
	if err != nil || commentID <= 0 {
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidParam, "无效的评论ID"))
		return
	}
	var req approveCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}
	if err := h.svc.AdminApprove(c.Request.Context(), commentID, req.Status); err != nil {
		common.FailWithError(c, types.NewAppError(types.ErrCodeBadRequest, err.Error()))
		return
	}
	common.Success(c, nil)
}

// AdminList 管理员评论列表
func (h *CommentHandler) AdminList(c *gin.Context) {
	page := getPage(c)
	size := getSize(c)
	status := c.Query("status")

	total, rows, err := h.svc.AdminList(c.Request.Context(), page, size, status)
	if err != nil {
		common.FailWithError(c, types.WrapAppError(types.ErrCodeDBError, err.Error(), err))
		return
	}
	common.Success(c, map[string]any{"total": total, "rows": rows})
}

// Random 随机获取已通过评论
func (h *CommentHandler) Random(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "5"))
	list, err := h.svc.Random(c.Request.Context(), limit)
	if err != nil {
		common.FailWithError(c, types.WrapAppError(types.ErrCodeDBError, err.Error(), err))
		return
	}
	common.Success(c, list)
}
