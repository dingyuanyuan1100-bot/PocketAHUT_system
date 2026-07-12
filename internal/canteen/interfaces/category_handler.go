package interfaces

import (
	"github.com/domye/campus/internal/shared"
	canteenDB "github.com/domye/campus/storage/database/canteen"
	"github.com/gin-gonic/gin"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
)

// ---------- 分类 ----------

func (h *Handler) ListCategories(c *gin.Context) {
	list, err := h.svc.ListCategories()
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, list)
}

func (h *Handler) CreateCategory(c *gin.Context) {
	var req canteenDB.DishCategory
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}
	if err := h.svc.CreateCategory(&req); err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, req)
}

func (h *Handler) UpdateCategory(c *gin.Context) {
	id := shared.GetPathInt(c, "id")
	if id <= 0 {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无效的分类ID"))
		return
	}
	var data map[string]any
	if err := c.ShouldBindJSON(&data); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}
	delete(data, "id")
	if err := h.svc.UpdateCategory(id, data); err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, nil)
}

func (h *Handler) DeleteCategory(c *gin.Context) {
	id := shared.GetPathInt(c, "id")
	if id <= 0 {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无效的分类ID"))
		return
	}
	if err := h.svc.DeleteCategory(id); err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, nil)
}
