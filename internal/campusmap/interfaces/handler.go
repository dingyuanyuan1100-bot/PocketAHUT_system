package interfaces

import (
	"strconv"

	"github.com/domye/campus/internal/campusmap/application"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// Handler HTTP 请求处理器，封装校园地图的所有路由入口
type Handler struct {
	svc *application.Service
}

func NewHandler(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}

// pathID 从路径参数中解析正整数 ID，失败时自动返回错误响应
func pathID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无效的ID"))
		return 0, false
	}
	return id, true
}

// ---------- 前台公开 API ----------

// Bootstrap godoc
// @Summary 获取初始化数据
// @Tags 校园地图
// @Success 200 {object} response.Response{data=application.BootstrapVO}
// @Router /campus-map/bootstrap [get]
func (h *Handler) Bootstrap(c *gin.Context) {
	vo, err := h.svc.Bootstrap(c.Request.Context())
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, "校园地图数据操作失败", err))
		return
	}
	response.Success(c, vo)
}

// ListPlaces godoc
// @Summary 地点列表
// @Tags 校园地图
// @Router /campus-map/places [get]
func (h *Handler) ListPlaces(c *gin.Context) {
	page := httputil.GetPage(c)
	size := httputil.GetQueryInt(c, "size")
	if size < 1 {
		size = 100
	}
	vo, err := h.svc.ListPlaces(c.Request.Context(), application.PlaceFilter{
		CampusID:   httputil.GetQueryInt(c, "campus_id"),
		CategoryID: httputil.GetQueryInt(c, "category_id"),
		Keyword:    c.Query("keyword"),
		Page:       page,
		Size:       size,
		MinLat:     httputil.GetQueryFloat(c, "min_lat"),
		MaxLat:     httputil.GetQueryFloat(c, "max_lat"),
		MinLng:     httputil.GetQueryFloat(c, "min_lng"),
		MaxLng:     httputil.GetQueryFloat(c, "max_lng"),
	}, true)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, "校园地图数据操作失败", err))
		return
	}
	response.Success(c, vo)
}

// GetPlace godoc
// @Summary 地点详情
// @Tags 校园地图
// @Router /campus-map/places/{id} [get]
func (h *Handler) GetPlace(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	row, err := h.svc.GetPlaceByID(c.Request.Context(), id, true)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeNotFound, "地点不存在或未发布"))
		return
	}
	response.Success(c, row)
}

// ViewPlace godoc
// @Summary 增加浏览数
// @Tags 校园地图
// @Router /campus-map/places/{id}/view [post]
func (h *Handler) ViewPlace(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.svc.IncrementViews(c.Request.Context(), id); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeNotFound, "地点不存在或未发布"))
		return
	}
	response.Success(c, nil)
}

// Trending godoc
// @Summary 热门地点
// @Tags 校园地图
// @Router /campus-map/trending [get]
func (h *Handler) Trending(c *gin.Context) {
	rows, err := h.svc.Trending(c.Request.Context(), httputil.GetQueryInt(c, "campus_id"), httputil.GetQueryInt(c, "limit"))
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, "校园地图数据操作失败", err))
		return
	}
	response.Success(c, rows)
}

// ---------- 后台管理 API ----------

// AdminListCategories godoc
// @Summary 分类列表（管理）
// @Tags 校园地图管理
// @Security AdminAuth
// @Router /admin/campus-map/categories [get]
func (h *Handler) AdminListCategories(c *gin.Context) {
	rows, err := h.svc.ListCategories(c.Request.Context())
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, "校园地图数据操作失败", err))
		return
	}
	response.Success(c, rows)
}

// AdminSaveCategory godoc
// @Summary 创建/更新分类
// @Tags 校园地图管理
// @Security AdminAuth
// @Router /admin/campus-map/categories [post]
// @Router /admin/campus-map/categories/{id} [put]
func (h *Handler) AdminSaveCategory(c *gin.Context) {
	var req application.SaveCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, err.Error()))
		return
	}
	if id := httputil.GetPathInt(c, "id"); id > 0 {
		req.ID = id
	}
	vo, err := h.svc.SaveCategory(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, vo)
}

// AdminDeleteCategory godoc
// @Summary 删除分类
// @Tags 校园地图管理
// @Security AdminAuth
// @Router /admin/campus-map/categories/{id} [delete]
func (h *Handler) AdminDeleteCategory(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.svc.DeleteCategory(c.Request.Context(), id); err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, "校园地图数据操作失败", err))
		return
	}
	response.Success(c, nil)
}

// AdminListPlaces godoc
// @Summary 地点列表（管理）
// @Tags 校园地图管理
// @Security AdminAuth
// @Router /admin/campus-map/places [get]
func (h *Handler) AdminListPlaces(c *gin.Context) {
	page := httputil.GetPage(c)
	size := httputil.GetSize(c)
	vo, err := h.svc.ListPlaces(c.Request.Context(), application.PlaceFilter{
		CampusID:   httputil.GetQueryInt(c, "campus_id"),
		CategoryID: httputil.GetQueryInt(c, "category_id"),
		Keyword:    c.Query("keyword"),
		Status:     c.Query("status"),
		Page:       page,
		Size:       size,
	}, false)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, "校园地图数据操作失败", err))
		return
	}
	response.Success(c, vo)
}

// AdminGetPlace godoc
// @Summary 地点详情（管理）
// @Tags 校园地图管理
// @Security AdminAuth
// @Router /admin/campus-map/places/{id} [get]
func (h *Handler) AdminGetPlace(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	row, err := h.svc.GetPlaceByID(c.Request.Context(), id, false)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeNotFound, "地点不存在"))
		return
	}
	response.Success(c, row)
}

// AdminSavePlace godoc
// @Summary 创建/更新地点
// @Tags 校园地图管理
// @Security AdminAuth
// @Router /admin/campus-map/places [post]
// @Router /admin/campus-map/places/{id} [put]
func (h *Handler) AdminSavePlace(c *gin.Context) {
	var req application.SavePlaceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, err.Error()))
		return
	}
	if id := httputil.GetPathInt(c, "id"); id > 0 {
		req.ID = id
	}
	row, err := h.svc.SavePlace(c.Request.Context(), &req)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, err.Error(), err))
		return
	}
	response.Success(c, row)
}

// AdminDeletePlace godoc
// @Summary 删除地点
// @Tags 校园地图管理
// @Security AdminAuth
// @Router /admin/campus-map/places/{id} [delete]
func (h *Handler) AdminDeletePlace(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.svc.DeletePlace(c.Request.Context(), id); err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, "校园地图数据操作失败", err))
		return
	}
	response.Success(c, nil)
}
