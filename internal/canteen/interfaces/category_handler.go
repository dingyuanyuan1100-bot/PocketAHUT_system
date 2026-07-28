package interfaces

import (
	"github.com/domye/campus/internal/canteen/application"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// ---------- 分类 ----------

// ListCategories godoc
// @Summary 分类列表
// @Description 获取菜品分类列表
// @Tags 食堂管理
// @Security AdminAuth
// @Success 200 {object} response.Response{data=[]canteenDB.DishCategory}
// @Router /admin/dish-category [get]
func (h *Handler) ListCategories(c *gin.Context) {
	list, err := h.svc.ListCategories(c.Request.Context())
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, list)
}

// CreateCategory godoc
// @Summary 创建分类
// @Description 创建菜品分类
// @Tags 食堂管理
// @Security AdminAuth
// @Param request body application.CreateCategoryRequest true "分类信息"
// @Success 200 {object} response.Response{data=canteenDB.DishCategory}
// @Failure 400 {object} response.Response "参数错误"
// @Router /admin/dish-category [post]
func (h *Handler) CreateCategory(c *gin.Context) {
	var req application.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}
	cat, err := h.svc.CreateCategory(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, cat)
}

// UpdateCategory godoc
// @Summary 更新分类
// @Description 更新菜品分类信息
// @Tags 食堂管理
// @Security AdminAuth
// @Param id path int true "分类ID"
// @Param request body object true "分类更新字段"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response "参数错误"
// @Router /admin/dish-category/{id} [put]
func (h *Handler) UpdateCategory(c *gin.Context) {
	id := httputil.GetPathInt(c, "id")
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
	if err := h.svc.UpdateCategory(c.Request.Context(), id, data); err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, nil)
}

// DeleteCategory godoc
// @Summary 删除分类
// @Description 删除菜品分类
// @Tags 食堂管理
// @Security AdminAuth
// @Param id path int true "分类ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response "参数错误"
// @Router /admin/dish-category/{id} [delete]
func (h *Handler) DeleteCategory(c *gin.Context) {
	id := httputil.GetPathInt(c, "id")
	if id <= 0 {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无效的分类ID"))
		return
	}
	if err := h.svc.DeleteCategory(c.Request.Context(), id); err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, nil)
}
