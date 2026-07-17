package campusmap

import (
		"strconv"

	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
	campusmapDB "github.com/domye/campus/storage/database/campusmap"
	"github.com/gin-gonic/gin"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func pathID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "无效的ID"))
		return 0, false
	}
	return id, true
}
func intQuery(c *gin.Context, key string) int { v, _ := strconv.Atoi(c.Query(key)); return v }
func floatQuery(c *gin.Context, key string) float64 {
	v, _ := strconv.ParseFloat(c.Query(key), 64)
	return v
}
func dbFailure(c *gin.Context, err error) {
	response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, "校园地图数据操作失败", err))
}
func badRequest(c *gin.Context, err error) {
	response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, err.Error()))
}

func (h *Handler) Bootstrap(c *gin.Context) {
	vo, err := h.svc.Bootstrap(c.Request.Context())
	if err != nil {
		dbFailure(c, err)
		return
	}
	response.Success(c, vo)
}
func (h *Handler) ListPlaces(c *gin.Context) {
	page := intQuery(c, "page")
	size := intQuery(c, "size")
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 100
	}
	vo, err := h.svc.ListPlaces(c.Request.Context(), campusmapDB.PlaceFilter{CampusID: intQuery(c, "campus_id"), CategoryID: intQuery(c, "category_id"), Keyword: c.Query("keyword"), Page: page, Size: size, MinLat: floatQuery(c, "min_lat"), MaxLat: floatQuery(c, "max_lat"), MinLng: floatQuery(c, "min_lng"), MaxLng: floatQuery(c, "max_lng")}, true)
	if err != nil {
		dbFailure(c, err)
		return
	}
	response.Success(c, vo)
}
func (h *Handler) GetPlace(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	row, err := h.svc.GetPlace(c.Request.Context(), id, true)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeNotFound, "地点不存在或未发布"))
		return
	}
	response.Success(c, row)
}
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
func (h *Handler) Trending(c *gin.Context) {
	rows, err := h.svc.Trending(c.Request.Context(), intQuery(c, "campus_id"), intQuery(c, "limit"))
	if err != nil {
		dbFailure(c, err)
		return
	}
	response.Success(c, rows)
}

func (h *Handler) AdminListCampuses(c *gin.Context) {
	rows, err := h.svc.repo.ListCampuses(c.Request.Context(), false)
	if err != nil {
		dbFailure(c, err)
		return
	}
	response.Success(c, rows)
}
func (h *Handler) AdminSaveCampus(c *gin.Context) {
	var row campusmapDB.Campus
	if err := c.ShouldBindJSON(&row); err != nil {
		badRequest(c, err)
		return
	}
	if c.Param("id") != "" {
		id, ok := pathID(c)
		if !ok {
			return
		}
		row.ID = id
	}
	if err := h.svc.SaveCampus(c.Request.Context(), &row); err != nil {
		badRequest(c, err)
		return
	}
	response.Success(c, row)
}
func (h *Handler) AdminDeleteCampus(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.svc.repo.DeleteCampus(c.Request.Context(), id); err != nil {
		dbFailure(c, err)
		return
	}
	response.Success(c, nil)
}
func (h *Handler) AdminListCategories(c *gin.Context) {
	rows, err := h.svc.repo.ListCategories(c.Request.Context(), false)
	if err != nil {
		dbFailure(c, err)
		return
	}
	response.Success(c, rows)
}
func (h *Handler) AdminSaveCategory(c *gin.Context) {
	var row campusmapDB.Category
	if err := c.ShouldBindJSON(&row); err != nil {
		badRequest(c, err)
		return
	}
	if c.Param("id") != "" {
		id, ok := pathID(c)
		if !ok {
			return
		}
		row.ID = id
	}
	if err := h.svc.SaveCategory(c.Request.Context(), &row); err != nil {
		badRequest(c, err)
		return
	}
	response.Success(c, row)
}
func (h *Handler) AdminDeleteCategory(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.svc.repo.DeleteCategory(c.Request.Context(), id); err != nil {
		dbFailure(c, err)
		return
	}
	response.Success(c, nil)
}
func (h *Handler) AdminListPlaces(c *gin.Context) {
	page := intQuery(c, "page")
	size := intQuery(c, "size")
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	vo, err := h.svc.ListPlaces(c.Request.Context(), campusmapDB.PlaceFilter{CampusID: intQuery(c, "campus_id"), CategoryID: intQuery(c, "category_id"), Keyword: c.Query("keyword"), Status: c.Query("status"), Page: page, Size: size}, false)
	if err != nil {
		dbFailure(c, err)
		return
	}
	response.Success(c, vo)
}
func (h *Handler) AdminGetPlace(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	row, err := h.svc.GetPlace(c.Request.Context(), id, false)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeNotFound, "地点不存在"))
		return
	}
	response.Success(c, row)
}
func (h *Handler) AdminSavePlace(c *gin.Context) {
	var row campusmapDB.Place
	if err := c.ShouldBindJSON(&row); err != nil {
		badRequest(c, err)
		return
	}
	if c.Param("id") != "" {
		id, ok := pathID(c)
		if !ok {
			return
		}
		row.ID = id
	}
	if err := h.svc.SavePlace(c.Request.Context(), &row); err != nil {
		badRequest(c, err)
		return
	}
	response.Success(c, row)
}
func (h *Handler) AdminDeletePlace(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.svc.repo.DeletePlace(c.Request.Context(), id); err != nil {
		dbFailure(c, err)
		return
	}
	response.Success(c, nil)
}
func (h *Handler) AdminImportPlaces(c *gin.Context) {
	var req struct {
		Rows []campusmapDB.Place `json:"rows"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	count, err := h.svc.ImportPlaces(c.Request.Context(), req.Rows)
	if err != nil {
		badRequest(c, err)
		return
	}
	response.Success(c, gin.H{"imported": count})
}

