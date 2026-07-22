package interfaces

import (
	"github.com/domye/campus/internal/canteen/application"
	"github.com/domye/campus/pkg/httputil"
	canteenDB "github.com/domye/campus/storage/database/canteen"
	"github.com/gin-gonic/gin"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
)

// ---------- 窗口 ----------

// ListWindows godoc
// @Summary 窗口列表
// @Description 查询窗口列表，支持按校区/食堂/关键词筛选
// @Tags 食堂管理
// @Security AdminAuth
// @Param campus_id query int false "校区ID"
// @Param canteen_id query int false "食堂ID"
// @Param keyword query string false "关键词"
// @Param page query int false "页码"
// @Param size query int false "每页条数"
// @Success 200 {object} response.Response{data=object}
// @Router /admin/window [get]
func (h *Handler) ListWindows(c *gin.Context) {
	q := &application.WindowQuery{
		Page:      httputil.GetPage(c),
		Size:      httputil.GetSize(c),
		CampusID:  httputil.GetQueryInt(c, "campus_id"),
		CanteenID: httputil.GetQueryInt(c, "canteen_id"),
		Keyword:   c.Query("keyword"),
	}
	resp, err := h.svc.ListWindows(c.Request.Context(), q)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, resp)
}

// CreateWindow godoc
// @Summary 创建窗口
// @Description 创建新的食堂窗口
// @Tags 食堂管理
// @Security AdminAuth
// @Param request body canteenDB.Window true "窗口信息"
// @Success 200 {object} response.Response{data=canteenDB.Window}
// @Failure 400 {object} response.Response "参数错误"
// @Router /admin/window [post]
func (h *Handler) CreateWindow(c *gin.Context) {
	var req canteenDB.Window
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}
	if err := h.svc.CreateWindow(c.Request.Context(), &req); err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, req)
}

// UpdateWindow godoc
// @Summary 更新窗口
// @Description 更新食堂窗口信息
// @Tags 食堂管理
// @Security AdminAuth
// @Param id path int true "窗口ID"
// @Param request body object true "窗口更新字段"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response "参数错误"
// @Router /admin/window/{id} [put]
func (h *Handler) UpdateWindow(c *gin.Context) {
	id := httputil.GetPathInt(c, "id")
	if id <= 0 {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无效的窗口ID"))
		return
	}
	var data map[string]any
	if err := c.ShouldBindJSON(&data); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}
	delete(data, "id")
	if err := h.svc.UpdateWindow(c.Request.Context(), id, data); err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, nil)
}

// DeleteWindow godoc
// @Summary 删除窗口
// @Description 删除食堂窗口
// @Tags 食堂管理
// @Security AdminAuth
// @Param id path int true "窗口ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response "参数错误"
// @Router /admin/window/{id} [delete]
func (h *Handler) DeleteWindow(c *gin.Context) {
	id := httputil.GetPathInt(c, "id")
	if id <= 0 {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无效的窗口ID"))
		return
	}
	if err := h.svc.DeleteWindow(c.Request.Context(), id); err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, nil)
}
