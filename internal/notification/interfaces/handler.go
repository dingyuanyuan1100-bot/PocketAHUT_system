package interfaces

import (
	"strconv"

	"github.com/domye/campus/internal/notification/application"
	notifDomain "github.com/domye/campus/internal/notification/domain"
	"github.com/domye/campus/internal/shared"
	"github.com/gin-gonic/gin"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
)

// Handler 通知公告 HTTP 处理器
type Handler struct {
	svc *application.Service
}

// NewHandler 创建通知公告处理器
func NewHandler(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}

// GetLatest 获取最新通知
func (h *Handler) GetLatest(c *gin.Context) {
	since := c.Query("since")
	n, err := h.svc.GetLatest(c.Request.Context(), since)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, n)
}

// List 通知列表
func (h *Handler) List(c *gin.Context) {
	q := &application.Query{
		Page:   shared.GetPage(c),
		Size:   shared.GetSize(c),
		Status: c.Query("status"),
	}

	resp, err := h.svc.List(c.Request.Context(), q)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, resp)
}

// Create 新增通知
func (h *Handler) Create(c *gin.Context) {
	var req notifDomain.CreateNotificationReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}
	if req.Title == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "标题不能为空"))
		return
	}
	if req.Content == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "内容不能为空"))
		return
	}
	n, err := h.svc.Create(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, n)
}

// Update 编辑通知
func (h *Handler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无效的通知ID"))
		return
	}
	var req notifDomain.UpdateNotificationReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}
	if req.Title == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "标题不能为空"))
		return
	}
	if req.Content == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "内容不能为空"))
		return
	}
	n, err := h.svc.Update(c.Request.Context(), id, &req)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, n)
}

// Delete 删除通知
func (h *Handler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无效的通知ID"))
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, nil)
}
