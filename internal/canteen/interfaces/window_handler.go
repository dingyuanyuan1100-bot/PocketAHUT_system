package interfaces

import (
	"github.com/domye/campus/internal/canteen/application"
	"github.com/domye/campus/internal/shared"
	canteenDB "github.com/domye/campus/storage/database/canteen"
	"github.com/gin-gonic/gin"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
)

// ---------- 窗口 ----------

func (h *Handler) ListWindows(c *gin.Context) {
	q := &application.WindowQuery{
		Page:      shared.GetPage(c),
		Size:      shared.GetSize(c),
		CampusID:  shared.GetQueryInt(c, "campus_id"),
		CanteenID: shared.GetQueryInt(c, "canteen_id"),
		Keyword:   c.Query("keyword"),
	}
	resp, err := h.svc.ListWindows(q)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, resp)
}

func (h *Handler) CreateWindow(c *gin.Context) {
	var req canteenDB.Window
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}
	if err := h.svc.CreateWindow(&req); err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, req)
}

func (h *Handler) UpdateWindow(c *gin.Context) {
	id := shared.GetPathInt(c, "id")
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
	if err := h.svc.UpdateWindow(id, data); err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, nil)
}

func (h *Handler) DeleteWindow(c *gin.Context) {
	id := shared.GetPathInt(c, "id")
	if id <= 0 {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无效的窗口ID"))
		return
	}
	if err := h.svc.DeleteWindow(id); err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, nil)
}
