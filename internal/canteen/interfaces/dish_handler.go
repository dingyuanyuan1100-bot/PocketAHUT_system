package interfaces

import (
	"strconv"

	"github.com/domye/campus/internal/canteen/application"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// ---------- 菜品 ----------

// ListDishes godoc
// @Summary 菜品列表
// @Description 查询菜品列表，支持多维度筛选
// @Tags 食堂管理
// @Security AdminAuth
// @Param campus_id query int false "校区ID"
// @Param canteen_id query int false "食堂ID"
// @Param window_id query int false "窗口ID"
// @Param category_id query int false "分类ID"
// @Param keyword query string false "关键词"
// @Param status query int false "状态"
// @Param price_min query number false "最低价格"
// @Param price_max query number false "最高价格"
// @Param page query int false "页码"
// @Param size query int false "每页条数"
// @Success 200 {object} response.Response{data=object}
// @Router /admin/dish [get]
func (h *Handler) ListDishes(c *gin.Context) {
	q := &application.DishQuery{
		Page:       httputil.GetPage(c),
		Size:       httputil.GetSize(c),
		CampusID:   httputil.GetQueryInt(c, "campus_id"),
		CanteenID:  httputil.GetQueryInt(c, "canteen_id"),
		WindowID:   httputil.GetQueryInt(c, "window_id"),
		CategoryID: httputil.GetQueryInt(c, "category_id"),
		Keyword:    c.Query("keyword"),
		Status:     httputil.GetQueryInt(c, "status"),
	}
	if v := c.Query("price_min"); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: price_min 必须是数字"))
			return
		}
		q.PriceMin = f
	}
	if v := c.Query("price_max"); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: price_max 必须是数字"))
			return
		}
		q.PriceMax = f
	}

	resp, err := h.svc.ListDishes(c.Request.Context(), q)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, resp)
}

// CreateDish godoc
// @Summary 创建菜品
// @Description 创建新的菜品
// @Tags 食堂管理
// @Security AdminAuth
// @Param request body application.CreateDishRequest true "菜品信息"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response "参数错误"
// @Router /admin/dish [post]
func (h *Handler) CreateDish(c *gin.Context) {
	var req application.CreateDishRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}
	dish, err := h.svc.CreateDish(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, dish)
}

// UpdateDish godoc
// @Summary 更新菜品
// @Description 更新菜品信息
// @Tags 食堂管理
// @Security AdminAuth
// @Param id path int true "菜品ID"
// @Param request body object true "菜品更新字段"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response "参数错误"
// @Router /admin/dish/{id} [put]
func (h *Handler) UpdateDish(c *gin.Context) {
	id := httputil.GetPathInt(c, "id")
	if id <= 0 {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无效的菜品ID"))
		return
	}
	var data map[string]any
	if err := c.ShouldBindJSON(&data); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}
	delete(data, "id")
	if err := h.svc.UpdateDish(c.Request.Context(), id, data); err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, nil)
}

// DeleteDish godoc
// @Summary 删除菜品
// @Description 删除指定菜品
// @Tags 食堂管理
// @Security AdminAuth
// @Param id path int true "菜品ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response "参数错误"
// @Router /admin/dish/{id} [delete]
func (h *Handler) DeleteDish(c *gin.Context) {
	id := httputil.GetPathInt(c, "id")
	if id <= 0 {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无效的菜品ID"))
		return
	}
	if err := h.svc.DeleteDish(c.Request.Context(), id); err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, nil)
}

// BatchCreateDishes godoc
// @Summary 批量导入菜品
// @Description 批量导入菜品到指定窗口
// @Tags 食堂管理
// @Security AdminAuth
// @Param request body application.BatchCreateDishRequest true "批量导入信息"
// @Success 200 {object} response.Response{data=object}
// @Failure 400 {object} response.Response "参数错误"
// @Router /admin/dish/batch [post]
func (h *Handler) BatchCreateDishes(c *gin.Context) {
	var req application.BatchCreateDishRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}
	if len(req.Dishes) == 0 {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "至少需要导入一条菜品"))
		return
	}
	count, err := h.svc.BatchCreateDishes(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, map[string]int{"imported": count})
}

// ---------- 比价 ----------

// Compare godoc
// @Summary 菜品比价
// @Description 跨食堂/窗口比价，支持按价格排序
// @Tags 食堂管理
// @Param campus_id query int false "校区ID"
// @Param canteen_id query int false "食堂ID"
// @Param category_id query int false "分类ID"
// @Param keyword query string false "关键词"
// @Param sort query string false "排序方式: asc(升序)/desc(降序)，默认 asc" Enums(asc, desc)
// @Param page query int false "页码"
// @Param size query int false "每页条数"
// @Success 200 {object} response.Response{data=object}
// @Router /canteen/compare [get]
func (h *Handler) Compare(c *gin.Context) {
	q := &application.CompareQuery{
		Page:       httputil.GetPage(c),
		Size:       httputil.GetSize(c),
		CampusID:   httputil.GetQueryInt(c, "campus_id"),
		CanteenID:  httputil.GetQueryInt(c, "canteen_id"),
		CategoryID: httputil.GetQueryInt(c, "category_id"),
		Keyword:    c.Query("keyword"),
	}
	q.Sort = c.Query("sort")
	if q.Sort != "desc" {
		q.Sort = "asc"
	}

	resp, err := h.svc.Compare(c.Request.Context(), q)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, resp)
}
