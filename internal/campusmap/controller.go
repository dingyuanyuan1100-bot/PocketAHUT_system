package campusmap

import (
	"net/http"
	"strconv"
	"strings"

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
func (h *Handler) PlanRoute(c *gin.Context) {
	var req RoutePlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	plan, outside, appErr := h.svc.PlanRoute(c.Request.Context(), req)
	if appErr != nil {
		if outside != nil {
			response.FailWithErrorData(c, appErr, outside)
		} else {
			response.FailWithError(c, appErr)
		}
		return
	}
	response.Success(c, plan)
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

func (h *Handler) AdminListGraphs(c *gin.Context) {
	rows, err := h.svc.repo.ListGraphs(c.Request.Context(), intQuery(c, "campus_id"))
	if err != nil {
		dbFailure(c, err)
		return
	}
	response.Success(c, rows)
}
func (h *Handler) AdminSaveGraph(c *gin.Context) {
	var row campusmapDB.GraphVersion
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
	row.Status = campusmapDB.StatusDraft
	if err := h.svc.repo.SaveGraph(c.Request.Context(), &row); err != nil {
		dbFailure(c, err)
		return
	}
	response.Success(c, row)
}
func (h *Handler) AdminDeleteGraph(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.svc.repo.DeleteGraph(c.Request.Context(), id); err != nil {
		dbFailure(c, err)
		return
	}
	response.Success(c, nil)
}
func (h *Handler) AdminListNodes(c *gin.Context) {
	rows, err := h.svc.repo.ListNodes(c.Request.Context(), intQuery(c, "graph_id"))
	if err != nil {
		dbFailure(c, err)
		return
	}
	response.Success(c, rows)
}
func (h *Handler) AdminSaveNode(c *gin.Context) {
	var row campusmapDB.RouteNode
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
	if row.GraphID <= 0 || !validCoordinate(campusmapDB.GeoPoint{Latitude: row.Latitude, Longitude: row.Longitude}) {
		badRequest(c, errText("路网版本和节点坐标不能为空"))
		return
	}
	if err := h.svc.repo.SaveNode(c.Request.Context(), &row); err != nil {
		dbFailure(c, err)
		return
	}
	response.Success(c, row)
}
func (h *Handler) AdminDeleteNode(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.svc.repo.DeleteNode(c.Request.Context(), id); err != nil {
		dbFailure(c, err)
		return
	}
	response.Success(c, nil)
}
func (h *Handler) AdminListEdges(c *gin.Context) {
	rows, err := h.svc.repo.ListEdges(c.Request.Context(), intQuery(c, "graph_id"))
	if err != nil {
		dbFailure(c, err)
		return
	}
	response.Success(c, rows)
}
func (h *Handler) AdminSaveEdge(c *gin.Context) {
	var row campusmapDB.RouteEdge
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
	if err := h.svc.SaveEdge(c.Request.Context(), &row); err != nil {
		badRequest(c, err)
		return
	}
	response.Success(c, row)
}
func (h *Handler) AdminDeleteEdge(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.svc.repo.DeleteEdge(c.Request.Context(), id); err != nil {
		dbFailure(c, err)
		return
	}
	response.Success(c, nil)
}
func (h *Handler) AdminValidateGraph(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	vo, err := h.svc.ValidateGraph(c.Request.Context(), id)
	if err != nil {
		dbFailure(c, err)
		return
	}
	response.Success(c, vo)
}
func (h *Handler) AdminPublishGraph(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.svc.PublishGraph(c.Request.Context(), id); err != nil {
		badRequest(c, err)
		return
	}
	response.Success(c, nil)
}

func (h *Handler) AdminListBenchmarks(c *gin.Context) {
	rows, err := h.svc.repo.ListBenchmarks(c.Request.Context(), intQuery(c, "campus_id"))
	if err != nil {
		dbFailure(c, err)
		return
	}
	response.Success(c, rows)
}
func (h *Handler) AdminSaveBenchmark(c *gin.Context) {
	var row campusmapDB.RouteBenchmark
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
	if row.CampusID <= 0 || row.Name == "" || !validCoordinate(row.FromPoint) || !validCoordinate(row.ToPoint) {
		badRequest(c, errText("名称、校区和起终点坐标不能为空"))
		return
	}
	switch row.Verdict {
	case "passed", "detour", "impassable", "pending":
	default:
		row.Verdict = "pending"
	}
	if err := h.svc.repo.SaveBenchmark(c.Request.Context(), &row); err != nil {
		dbFailure(c, err)
		return
	}
	response.Success(c, row)
}
func (h *Handler) AdminDeleteBenchmark(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.svc.repo.DeleteBenchmark(c.Request.Context(), id); err != nil {
		dbFailure(c, err)
		return
	}
	response.Success(c, nil)
}
func (h *Handler) AdminRunBenchmark(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	row, err := h.svc.RunBenchmark(c.Request.Context(), id)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "腾讯路线测试失败", err))
		return
	}
	response.Success(c, row)
}
func (h *Handler) AdminBenchmarkReport(c *gin.Context) {
	vo, err := h.svc.BenchmarkReport(c.Request.Context(), intQuery(c, "campus_id"))
	if err != nil {
		dbFailure(c, err)
		return
	}
	response.Success(c, vo)
}

type errText string

func (e errText) Error() string { return string(e) }

func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"module": "campus-map", "status": "ok", "route_engine": strings.ToLower(h.svcRouteEngine())})
}
func (h *Handler) svcRouteEngine() string { return "configured" }
