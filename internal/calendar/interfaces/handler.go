package interfaces

import (
	"errors"

	"github.com/domye/campus/internal/calendar/application"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// Handler 校历 HTTP 处理器
type Handler struct {
	svc *application.Service
}

func NewHandler(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}

// ListPublished godoc
// @Summary 校历活动列表
// @Description 获取已发布的校历活动，按开始日期升序
// @Tags 校历
// @Success 200 {object} response.Response{data=[]application.CalendarVO}
// @Router /calendar [get]
func (h *Handler) ListPublished(c *gin.Context) {
	rows, err := h.svc.ListPublished(c.Request.Context())
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, "校历数据操作失败", err))
		return
	}
	response.Success(c, rows)
}

// AdminList godoc
// @Summary 校历活动列表（管理）
// @Tags 校历管理
// @Security AdminAuth
// @Router /admin/calendar [get]
func (h *Handler) AdminList(c *gin.Context) {
	rows, err := h.svc.AdminList(c.Request.Context())
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, "校历数据操作失败", err))
		return
	}
	response.Success(c, rows)
}

// AdminSave godoc
// @Summary 创建/更新校历活动
// @Tags 校历管理
// @Security AdminAuth
// @Router /admin/calendar [post]
// @Router /admin/calendar/{id} [put]
func (h *Handler) AdminSave(c *gin.Context) {
	var req application.SaveEventRequest
	if !httputil.BindJSON(c, &req) {
		return
	}
	if id := httputil.GetPathPositiveInt(c, "id"); id > 0 {
		req.ID = id
	}
	vo, err := h.svc.Save(c.Request.Context(), &req)
	if err != nil {
		var appErr *apperror.AppError
		if errors.As(err, &appErr) {
			response.FailWithError(c, appErr)
			return
		}
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, "校历数据操作失败", err))
		return
	}
	response.Success(c, vo)
}

// AdminDelete godoc
// @Summary 删除校历活动
// @Tags 校历管理
// @Security AdminAuth
// @Router /admin/calendar/{id} [delete]
func (h *Handler) AdminDelete(c *gin.Context) {
	id := httputil.GetPathPositiveInt(c, "id")
	if id <= 0 {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无效的ID"))
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, "校历数据操作失败", err))
		return
	}
	response.Success(c, nil)
}
