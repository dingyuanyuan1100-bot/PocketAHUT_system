package interfaces

import (
	"strconv"

	"github.com/domye/campus/internal/canteen/application"
	"github.com/domye/campus/internal/shared"
	canteenDB "github.com/domye/campus/storage/database/canteen"
	"github.com/gin-gonic/gin"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
)

// Handler 食堂管理 HTTP 处理器
type Handler struct {
	svc *application.Service
}

// NewHandler 创建食堂管理处理器
func NewHandler(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}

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

// ---------- 菜品 ----------

func (h *Handler) ListDishes(c *gin.Context) {
	q := &application.DishQuery{
		Page:       shared.GetPage(c),
		Size:       shared.GetSize(c),
		CampusID:   shared.GetQueryInt(c, "campus_id"),
		CanteenID:  shared.GetQueryInt(c, "canteen_id"),
		WindowID:   shared.GetQueryInt(c, "window_id"),
		CategoryID: shared.GetQueryInt(c, "category_id"),
		Keyword:    c.Query("keyword"),
		Status:     shared.GetQueryInt(c, "status"),
	}
	q.PriceMin, _ = strconv.ParseFloat(c.Query("price_min"), 64)
	q.PriceMax, _ = strconv.ParseFloat(c.Query("price_max"), 64)

	resp, err := h.svc.ListDishes(q)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, resp)
}

func (h *Handler) CreateDish(c *gin.Context) {
	var req canteenDB.Dish
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}
	if err := h.svc.CreateDish(&req); err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, req)
}

func (h *Handler) UpdateDish(c *gin.Context) {
	id := shared.GetPathInt(c, "id")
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
	if err := h.svc.UpdateDish(id, data); err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, nil)
}

func (h *Handler) DeleteDish(c *gin.Context) {
	id := shared.GetPathInt(c, "id")
	if id <= 0 {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无效的菜品ID"))
		return
	}
	if err := h.svc.DeleteDish(id); err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, nil)
}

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
	count, err := h.svc.BatchCreateDishes(&req)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, map[string]int{"imported": count})
}

// ---------- 比价 ----------

func (h *Handler) Compare(c *gin.Context) {
	q := &application.CompareQuery{
		Page:       shared.GetPage(c),
		Size:       shared.GetSize(c),
		CampusID:   shared.GetQueryInt(c, "campus_id"),
		CanteenID:  shared.GetQueryInt(c, "canteen_id"),
		CategoryID: shared.GetQueryInt(c, "category_id"),
		Keyword:    c.Query("keyword"),
	}
	q.Sort = c.Query("sort")
	if q.Sort != "desc" {
		q.Sort = "asc"
	}

	resp, err := h.svc.Compare(q)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, resp)
}
