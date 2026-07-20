package interfaces

import (
	"strconv"

	"github.com/domye/campus/internal/canteen/application"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// ---------- Handler ----------

// CommentHandler 评论 HTTP 处理器
type CommentHandler struct {
	svc *application.CommentService
}

// NewCommentHandler 创建评论处理器
func NewCommentHandler(svc *application.CommentService) *CommentHandler {
	return &CommentHandler{svc: svc}
}

type createCommentRequest struct {
	Content string `json:"content" binding:"required"`
}

type approveCommentRequest struct {
	Status int `json:"status" binding:"required"`
}

// CreateComment godoc
// @Summary 发表评论
// @Description 对食堂窗口发表评论
// @Tags 食堂评论
// @Security BearerAuth
// @Param id path int true "窗口ID"
// @Param request body createCommentRequest true "评论内容"
// @Success 200 {object} response.Response{data=object}
// @Failure 400 {object} response.Response "参数错误"
// @Failure 401 {object} response.Response "未登录"
// @Router /canteen/window/{id}/comments [post]
func (h *CommentHandler) CreateComment(c *gin.Context) {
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
	var req createCommentRequest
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

// ListComments godoc
// @Summary 评论列表
// @Description 获取窗口的评论列表
// @Tags 食堂评论
// @Param id path int true "窗口ID"
// @Param page query int false "页码"
// @Param size query int false "每页条数"
// @Success 200 {object} response.Response{data=object}
// @Failure 400 {object} response.Response "参数错误"
// @Router /canteen/window/{id}/comments [get]
func (h *CommentHandler) ListComments(c *gin.Context) {
	windowID, err := strconv.Atoi(c.Param("id"))
	if err != nil || windowID <= 0 {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无效的窗口ID"))
		return
	}
	page := httputil.GetPage(c)
	size := httputil.GetSize(c)
	currentUserID, _ := middleware.GetUserIDInt(c)

	total, list, err := h.svc.ListByWindow(c.Request.Context(), windowID, page, size, currentUserID)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, map[string]any{"total": total, "rows": list})
}

// DeleteComment godoc
// @Summary 删除评论
// @Description 删除自己的评论
// @Tags 食堂评论
// @Security BearerAuth
// @Param id path int true "窗口ID"
// @Param commentId path int true "评论ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response "参数错误"
// @Failure 401 {object} response.Response "未登录"
// @Router /canteen/window/{id}/comments/{commentId} [delete]
func (h *CommentHandler) DeleteComment(c *gin.Context) {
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

// AdminDeleteComment godoc
// @Summary 管理员删除评论
// @Description 管理员删除任意评论
// @Tags 食堂评论
// @Security AdminAuth
// @Param id path int true "窗口ID"
// @Param commentId path int true "评论ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response "参数错误"
// @Router /admin/window/{id}/comments/{commentId} [delete]
func (h *CommentHandler) AdminDeleteComment(c *gin.Context) {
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

// AdminApproveComment godoc
// @Summary 审核评论
// @Description 管理员审核评论状态
// @Tags 食堂评论
// @Security AdminAuth
// @Param id path int true "窗口ID"
// @Param commentId path int true "评论ID"
// @Param request body approveCommentRequest true "审核状态"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response "参数错误"
// @Router /admin/window/{id}/comments/{commentId}/approve [post]
func (h *CommentHandler) AdminApproveComment(c *gin.Context) {
	commentID, err := strconv.Atoi(c.Param("commentId"))
	if err != nil || commentID <= 0 {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无效的评论ID"))
		return
	}
	var req approveCommentRequest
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

// AdminListComments godoc
// @Summary 管理员评论列表
// @Description 管理员查看所有评论，支持状态筛选
// @Tags 食堂评论
// @Security AdminAuth
// @Param status query string false "状态筛选"
// @Param page query int false "页码"
// @Param size query int false "每页条数"
// @Success 200 {object} response.Response{data=object}
// @Router /admin/comments [get]
func (h *CommentHandler) AdminListComments(c *gin.Context) {
	page := httputil.GetPage(c)
	size := httputil.GetSize(c)
	status := c.Query("status")

	total, rows, err := h.svc.AdminList(c.Request.Context(), page, size, status)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, map[string]any{"total": total, "rows": rows})
}

// RandomComments godoc
// @Summary 随机评论
// @Description 随机获取已通过的评论
// @Tags 食堂评论
// @Param limit query int false "获取条数，默认5"
// @Success 200 {object} response.Response{data=[]object}
// @Router /canteen/comments/random [get]
func (h *CommentHandler) RandomComments(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "5"))
	list, err := h.svc.Random(c.Request.Context(), limit)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, list)
}
