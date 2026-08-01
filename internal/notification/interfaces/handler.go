package interfaces

import (
	"context"

	"github.com/domye/campus/internal/notification/application"
	notifDomain "github.com/domye/campus/internal/notification/domain"
	"github.com/domye/campus/pkg/httputil"
	"github.com/gin-gonic/gin"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
)

// ServiceInterface 通知公告业务接口，便于测试 mock
type ServiceInterface interface {
	GetLatest(ctx context.Context, since string) (*application.LatestVO, error)
	List(ctx context.Context, q *application.Query) (*apperror.PaginatedRows, error)
	Create(ctx context.Context, req *notifDomain.CreateNotificationReq) (*application.VO, error)
	Update(ctx context.Context, id int, req *notifDomain.UpdateNotificationReq) (*application.VO, error)
	Delete(ctx context.Context, id int) error
}

// Handler 通知公告 HTTP 处理器
type Handler struct {
	svc ServiceInterface
}

// NewHandler 创建通知公告处理器
func NewHandler(svc ServiceInterface) *Handler {
	return &Handler{svc: svc}
}

// GetLatest godoc
// @Summary 获取最新通知
// @Description 获取最新的通知公告（客户端用）
// @Tags 通知公告
// @Param since query string false "从指定时间之后获取，格式 RFC3339"
// @Success 200 {object} response.Response{data=[]application.LatestVO}
// @Failure 500 {object} response.Response "服务器错误"
// @Router /notification/latest [get]
func (h *Handler) GetLatest(c *gin.Context) {
	since := c.Query("since")
	n, err := h.svc.GetLatest(c.Request.Context(), since)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, n)
}

// List godoc
// @Summary 通知列表
// @Description 管理员查看通知公告列表
// @Tags 通知公告
// @Security AdminAuth
// @Param status query string false "状态: draft(草稿)/published(已发布)"
// @Param page query int false "页码"
// @Param size query int false "每页条数"
// @Success 200 {object} response.Response{data=object}
// @Router /admin/notification [get]
func (h *Handler) List(c *gin.Context) {
	q := &application.Query{
		Page:   httputil.GetPage(c),
		Size:   httputil.GetSize(c),
		Status: c.Query("status"),
	}

	resp, err := h.svc.List(c.Request.Context(), q)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, resp)
}

// Create godoc
// @Summary 新增通知
// @Description 管理员新增通知公告
// @Tags 通知公告
// @Security AdminAuth
// @Param request body notifDomain.CreateNotificationReq true "通知信息"
// @Success 200 {object} response.Response{data=domain.NotificationVO}
// @Failure 400 {object} response.Response "参数错误"
// @Router /admin/notification [post]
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

// pathID 从路径参数中解析正整数 ID，失败时自动返回错误响应
func pathID(c *gin.Context) (int, bool) {
	id := httputil.GetPathPositiveInt(c, "id")
	if id <= 0 {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无效的通知ID"))
		return 0, false
	}
	return id, true
}

// Update godoc
// @Summary 编辑通知
// @Description 管理员编辑通知公告
// @Tags 通知公告
// @Security AdminAuth
// @Param id path int true "通知ID"
// @Param request body notifDomain.UpdateNotificationReq true "通知信息"
// @Success 200 {object} response.Response{data=domain.NotificationVO}
// @Failure 400 {object} response.Response "参数错误"
// @Router /admin/notification/{id} [put]
func (h *Handler) Update(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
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

// Delete godoc
// @Summary 删除通知
// @Description 管理员删除通知公告
// @Tags 通知公告
// @Security AdminAuth
// @Param id path int true "通知ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response "参数错误"
// @Router /admin/notification/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, nil)
}
