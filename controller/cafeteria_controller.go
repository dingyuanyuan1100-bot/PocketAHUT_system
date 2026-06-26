package controller

import (
	"strconv"

	"github.com/domye/campus/common"
	"github.com/domye/campus/model"
	"github.com/domye/campus/service"
	"github.com/domye/campus/types"
	"github.com/gin-gonic/gin"
)

type CafeteriaHandler struct {
	svc *service.CafeteriaService
}

func NewCafeteriaHandler(svc *service.CafeteriaService) *CafeteriaHandler {
	return &CafeteriaHandler{svc: svc}
}

// ---------- 窗口 ----------

// ListWindows godoc
// @Summary 窗口列表
// @Description 查询食堂窗口列表，支持按校区、食堂、关键词筛选和分页
// @Tags 食堂管理
// @Security AdminAuth
// @Param page query int false "页码"
// @Param size query int false "每页条数"
// @Param campus_id query int false "校区ID"
// @Param cafeteria_id query int false "食堂ID"
// @Param keyword query string false "关键词"
// @Success 200 {object} common.Response{data=types.PaginatedRows}
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/window [get]
func (h *CafeteriaHandler) ListWindows(c *gin.Context) {
	var q types.WindowQuery
	q.Page = getPage(c)
	q.Size = getSize(c)
	q.CampusID, _ = strconv.Atoi(c.Query("campus_id"))
	q.CafeteriaID, _ = strconv.Atoi(c.Query("cafeteria_id"))
	q.Keyword = c.Query("keyword")

	resp, err := h.svc.ListWindows(&q)
	if err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, resp)
}

// ListWindowsCustomer godoc
// @Summary 窗口列表（客户）
// @Description 客户端查询食堂窗口列表，同 ListWindows 逻辑
// @Tags 食堂
// @Param page query int false "页码"
// @Param size query int false "每页条数"
// @Param campus_id query int false "校区ID"
// @Param cafeteria_id query int false "食堂ID"
// @Param keyword query string false "关键词"
// @Success 200 {object} common.Response{data=types.PaginatedRows}
// @Failure 500 {object} common.Response "服务器错误"
// @Router /cafeteria/windows [get]
func (h *CafeteriaHandler) ListWindowsCustomer(c *gin.Context) {
	h.ListWindows(c)
}

// CreateWindow godoc
// @Summary 新增窗口
// @Description 创建新的食堂窗口
// @Tags 食堂管理
// @Security AdminAuth
// @Param request body model.Window true "窗口信息"
// @Success 200 {object} common.Response{data=model.Window}
// @Failure 400 {object} common.Response "参数错误"
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/window [post]
func (h *CafeteriaHandler) CreateWindow(c *gin.Context) {
	var req model.Window
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	if err := h.svc.CreateWindow(&req); err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, req)
}

// UpdateWindow godoc
// @Summary 编辑窗口
// @Description 更新窗口信息（名称、食堂、校区、状态等）
// @Tags 食堂管理
// @Security AdminAuth
// @Param id path int true "窗口ID"
// @Param request body map[string]any true "更新字段"
// @Success 200 {object} common.Response
// @Failure 400 {object} common.Response "参数错误"
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/window/{id} [put]
func (h *CafeteriaHandler) UpdateWindow(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var data map[string]any
	if err := c.ShouldBindJSON(&data); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	delete(data, "id")
	if err := h.svc.UpdateWindow(id, data); err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, nil)
}

// DeleteWindow godoc
// @Summary 删除窗口
// @Description 删除食堂窗口（软删除）
// @Tags 食堂管理
// @Security AdminAuth
// @Param id path int true "窗口ID"
// @Success 200 {object} common.Response
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/window/{id} [delete]
func (h *CafeteriaHandler) DeleteWindow(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.svc.DeleteWindow(id); err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, nil)
}

// ---------- 分类 ----------

// ListCategories godoc
// @Summary 菜品分类列表
// @Description 查询所有菜品分类
// @Tags 食堂管理
// @Security AdminAuth
// @Success 200 {object} common.Response{data=[]model.DishCategory}
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/dish-category [get]
func (h *CafeteriaHandler) ListCategories(c *gin.Context) {
	list, err := h.svc.ListCategories()
	if err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, list)
}

// ListCategoriesCustomer godoc
// @Summary 菜品分类列表（客户）
// @Description 客户端查询所有菜品分类，同 ListCategories 逻辑
// @Tags 食堂
// @Success 200 {object} common.Response{data=[]model.DishCategory}
// @Failure 500 {object} common.Response "服务器错误"
// @Router /cafeteria/categories [get]
func (h *CafeteriaHandler) ListCategoriesCustomer(c *gin.Context) {
	h.ListCategories(c)
}

// CreateCategory godoc
// @Summary 新增菜品分类
// @Description 创建菜品分类（如面食、荤菜）
// @Tags 食堂管理
// @Security AdminAuth
// @Param request body model.DishCategory true "分类信息"
// @Success 200 {object} common.Response{data=model.DishCategory}
// @Failure 400 {object} common.Response "参数错误"
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/dish-category [post]
func (h *CafeteriaHandler) CreateCategory(c *gin.Context) {
	var req model.DishCategory
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	if err := h.svc.CreateCategory(&req); err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, req)
}

// UpdateCategory godoc
// @Summary 编辑菜品分类
// @Description 更新菜品分类名称或排序
// @Tags 食堂管理
// @Security AdminAuth
// @Param id path int true "分类ID"
// @Param request body map[string]any true "更新字段"
// @Success 200 {object} common.Response
// @Failure 400 {object} common.Response "参数错误"
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/dish-category/{id} [put]
func (h *CafeteriaHandler) UpdateCategory(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var data map[string]any
	if err := c.ShouldBindJSON(&data); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	delete(data, "id")
	if err := h.svc.UpdateCategory(id, data); err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, nil)
}

// DeleteCategory godoc
// @Summary 删除菜品分类
// @Description 删除菜品分类
// @Tags 食堂管理
// @Security AdminAuth
// @Param id path int true "分类ID"
// @Success 200 {object} common.Response
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/dish-category/{id} [delete]
func (h *CafeteriaHandler) DeleteCategory(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.svc.DeleteCategory(id); err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, nil)
}

// ---------- 菜品 ----------

// ListDishes godoc
// @Summary 菜品列表
// @Description 多条件查询菜品（支持校区、食堂、窗口、分类、关键词、价格区间、状态筛选和分页）
// @Tags 食堂管理
// @Security AdminAuth
// @Param page query int false "页码"
// @Param size query int false "每页条数"
// @Param campus_id query int false "校区ID"
// @Param cafeteria_id query int false "食堂ID"
// @Param window_id query int false "窗口ID"
// @Param category_id query int false "分类ID"
// @Param keyword query string false "菜品名称关键词"
// @Param price_min query number false "最低价"
// @Param price_max query number false "最高价"
// @Param status query int false "状态 1-在售 0-下架"
// @Success 200 {object} common.Response{data=types.PaginatedRows}
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/dish [get]
func (h *CafeteriaHandler) ListDishes(c *gin.Context) {
	var q types.DishQuery
	q.Page = getPage(c)
	q.Size = getSize(c)
	q.CampusID, _ = strconv.Atoi(c.Query("campus_id"))
	q.CafeteriaID, _ = strconv.Atoi(c.Query("cafeteria_id"))
	q.WindowID, _ = strconv.Atoi(c.Query("window_id"))
	q.CategoryID, _ = strconv.Atoi(c.Query("category_id"))
	q.Keyword = c.Query("keyword")
	q.PriceMin, _ = strconv.ParseFloat(c.Query("price_min"), 64)
	q.PriceMax, _ = strconv.ParseFloat(c.Query("price_max"), 64)
	q.Status, _ = strconv.Atoi(c.Query("status"))

	resp, err := h.svc.ListDishes(&q)
	if err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, resp)
}

// ListDishesCustomer godoc
// @Summary 菜品查询（客户）
// @Description 客户端多条件查询菜品，同 ListDishes 逻辑
// @Tags 食堂
// @Param page query int false "页码"
// @Param size query int false "每页条数"
// @Param campus_id query int false "校区ID"
// @Param cafeteria_id query int false "食堂ID"
// @Param window_id query int false "窗口ID"
// @Param category_id query int false "分类ID"
// @Param keyword query string false "菜品名称关键词"
// @Param price_min query number false "最低价"
// @Param price_max query number false "最高价"
// @Param status query int false "状态 1-在售 0-下架"
// @Success 200 {object} common.Response{data=types.PaginatedRows}
// @Failure 500 {object} common.Response "服务器错误"
// @Router /cafeteria/dishes [get]
func (h *CafeteriaHandler) ListDishesCustomer(c *gin.Context) {
	h.ListDishes(c)
}

// CreateDish godoc
// @Summary 新增菜品
// @Description 创建新菜品
// @Tags 食堂管理
// @Security AdminAuth
// @Param request body model.Dish true "菜品信息"
// @Success 200 {object} common.Response{data=model.Dish}
// @Failure 400 {object} common.Response "参数错误"
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/dish [post]
func (h *CafeteriaHandler) CreateDish(c *gin.Context) {
	var req model.Dish
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	if err := h.svc.CreateDish(&req); err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, req)
}

// UpdateDish godoc
// @Summary 编辑菜品
// @Description 更新菜品信息
// @Tags 食堂管理
// @Security AdminAuth
// @Param id path int true "菜品ID"
// @Param request body map[string]any true "更新字段"
// @Success 200 {object} common.Response
// @Failure 400 {object} common.Response "参数错误"
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/dish/{id} [put]
func (h *CafeteriaHandler) UpdateDish(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var data map[string]any
	if err := c.ShouldBindJSON(&data); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	delete(data, "id")
	if err := h.svc.UpdateDish(id, data); err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, nil)
}

// DeleteDish godoc
// @Summary 删除菜品
// @Description 删除菜品
// @Tags 食堂管理
// @Security AdminAuth
// @Param id path int true "菜品ID"
// @Success 200 {object} common.Response
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/dish/{id} [delete]
func (h *CafeteriaHandler) DeleteDish(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.svc.DeleteDish(id); err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, nil)
}

// BatchCreateDishes godoc
// @Summary 批量导入菜品
// @Description 同窗口批量导入菜品，减少重复操作
// @Tags 食堂管理
// @Security AdminAuth
// @Param request body types.BatchCreateDishRequest true "批量菜品数据"
// @Success 200 {object} common.Response{data=object}
// @Failure 400 {object} common.Response "参数错误"
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/dish/batch [post]
func (h *CafeteriaHandler) BatchCreateDishes(c *gin.Context) {
	var req types.BatchCreateDishRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	if len(req.Dishes) == 0 {
		common.Fail(c, 400, "至少需要导入一条菜品")
		return
	}
	count, err := h.svc.BatchCreateDishes(&req)
	if err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, map[string]int{"imported": count})
}

// ---------- 同义词 ----------

// ListSynonyms godoc
// @Summary 同义词列表
// @Description 查询同义词映射列表，支持关键词搜索和分页
// @Tags 食堂管理
// @Security AdminAuth
// @Param page query int false "页码"
// @Param size query int false "每页条数"
// @Param keyword query string false "搜索原始词或同义词"
// @Success 200 {object} common.Response{data=types.PaginatedRows}
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/synonym [get]
func (h *CafeteriaHandler) ListSynonyms(c *gin.Context) {
	page := getPage(c)
	size := getSize(c)
	keyword := c.Query("keyword")
	resp, err := h.svc.ListSynonyms(page, size, keyword)
	if err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, resp)
}

// CreateSynonym godoc
// @Summary 新增同义词
// @Description 创建食材同义词映射
// @Tags 食堂管理
// @Security AdminAuth
// @Param request body model.Synonym true "同义词信息"
// @Success 200 {object} common.Response{data=model.Synonym}
// @Failure 400 {object} common.Response "参数错误"
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/synonym [post]
func (h *CafeteriaHandler) CreateSynonym(c *gin.Context) {
	var req model.Synonym
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	if err := h.svc.CreateSynonym(&req); err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, req)
}

// UpdateSynonym godoc
// @Summary 编辑同义词
// @Description 更新同义词映射
// @Tags 食堂管理
// @Security AdminAuth
// @Param id path int true "同义词ID"
// @Param request body map[string]any true "更新字段"
// @Success 200 {object} common.Response
// @Failure 400 {object} common.Response "参数错误"
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/synonym/{id} [put]
func (h *CafeteriaHandler) UpdateSynonym(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var data map[string]any
	if err := c.ShouldBindJSON(&data); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	delete(data, "id")
	if err := h.svc.UpdateSynonym(id, data); err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, nil)
}

// DeleteSynonym godoc
// @Summary 删除同义词
// @Description 删除同义词映射
// @Tags 食堂管理
// @Security AdminAuth
// @Param id path int true "同义词ID"
// @Success 200 {object} common.Response
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/synonym/{id} [delete]
func (h *CafeteriaHandler) DeleteSynonym(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.svc.DeleteSynonym(id); err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, nil)
}

// ---------- 比价 ----------

// Compare godoc
// @Summary 菜品比价
// @Description 同分类模糊比价，支持全校跨食堂/单食堂，按价格升降序，聚合展示均价/最高/最低价
// @Tags 食堂
// @Param campus_id query int false "校区ID"
// @Param cafeteria_id query int false "食堂ID（为空则全校比价）"
// @Param category_id query int true "分类ID"
// @Param keyword query string false "菜品关键词"
// @Param sort query string false "排序 asc/desc（默认asc）"
// @Param page query int false "页码"
// @Param size query int false "每页条数"
// @Success 200 {object} common.Response{data=types.CompareResponse}
// @Failure 500 {object} common.Response "服务器错误"
// @Router /cafeteria/compare [get]
func (h *CafeteriaHandler) Compare(c *gin.Context) {
	var q types.CompareQuery
	q.Page = getPage(c)
	q.Size = getSize(c)
	q.CampusID, _ = strconv.Atoi(c.Query("campus_id"))
	q.CafeteriaID, _ = strconv.Atoi(c.Query("cafeteria_id"))
	q.CategoryID, _ = strconv.Atoi(c.Query("category_id"))
	q.Keyword = c.Query("keyword")
	q.Sort = c.Query("sort")
	if q.Sort != "desc" {
		q.Sort = "asc"
	}

	resp, err := h.svc.Compare(&q)
	if err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, resp)
}
