package campusmap

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/domye/campus/config"
	"github.com/domye/campus/pkg/apperror"
	campusmapDB "github.com/domye/campus/storage/database/campusmap"
)

type Service struct {
	repo    *campusmapDB.Repo
	tencent *TencentClient
	astar   AStarPlanner
	cfg     config.CampusMapConfig
}

const currentLocationBoundaryToleranceMeters = 80.0

func NewService(cfg config.CampusMapConfig, repo *campusmapDB.Repo) *Service {
	return &Service{repo: repo, tencent: NewTencentClient(cfg.TencentKey, cfg.TencentSecret), cfg: cfg}
}
func NewServiceWithRepo(repo *campusmapDB.Repo, tencent *TencentClient) *Service {
	return &Service{repo: repo, tencent: tencent}
}

func (s *Service) Bootstrap(ctx context.Context) (*BootstrapVO, error) {
	campuses, err := s.repo.ListCampuses(ctx, true)
	if err != nil {
		return nil, err
	}
	categories, err := s.repo.ListCategories(ctx, true)
	if err != nil {
		return nil, err
	}
	defaultID := 0
	if len(campuses) > 0 {
		defaultID = campuses[0].ID
	}
	return &BootstrapVO{Campuses: campuses, Categories: categories, DefaultCampusID: defaultID, RouteEngine: s.cfg.RouteEngine}, nil
}

func toPlaceSummary(p campusmapDB.Place) PlaceSummaryVO {
	cover := ""
	if len(p.Images) > 0 {
		cover = p.Images[0].URL
	}
	return PlaceSummaryVO{ID: p.ID, CampusID: p.CampusID, CategoryID: p.CategoryID, CategoryName: p.Category.Name, CategoryIcon: p.Category.Icon, CategoryColor: p.Category.Color, Name: p.Name, Aliases: p.Aliases, Description: p.Description, Latitude: p.Latitude, Longitude: p.Longitude, CoverURL: cover, ViewCount: p.ViewCount, Entrances: p.Entrances}
}

func (s *Service) ListPlaces(ctx context.Context, f campusmapDB.PlaceFilter, public bool) (*PlaceListVO, error) {
	if public {
		f.Status = campusmapDB.StatusPublished
	}
	total, rows, err := s.repo.ListPlaces(ctx, f)
	if err != nil {
		return nil, err
	}
	out := make([]PlaceSummaryVO, len(rows))
	for i, row := range rows {
		out[i] = toPlaceSummary(row)
	}
	return &PlaceListVO{Total: total, Rows: out}, nil
}
func (s *Service) GetPlace(ctx context.Context, id int, public bool) (*campusmapDB.Place, error) {
	return s.repo.GetPlace(ctx, id, public)
}
func (s *Service) IncrementViews(ctx context.Context, id int) error {
	return s.repo.IncrementViews(ctx, id)
}
func (s *Service) Trending(ctx context.Context, campusID, limit int) ([]PlaceSummaryVO, error) {
	rows, err := s.repo.Trending(ctx, campusID, limit)
	if err != nil {
		return nil, err
	}
	out := make([]PlaceSummaryVO, len(rows))
	for i, row := range rows {
		out[i] = toPlaceSummary(row)
	}
	return out, nil
}

type endpointCandidate struct {
	point    campusmapDB.GeoPoint
	entrance *campusmapDB.Entrance
}

func (s *Service) resolveEndpoint(ctx context.Context, campusID int, ep RouteEndpoint) ([]endpointCandidate, *apperror.AppError) {
	if ep.Type == "place" || ep.Type == "gate" {
		if ep.PlaceID <= 0 {
			return nil, apperror.NewAppError(apperror.ErrCodeInvalidEndpoint, "请选择有效地点")
		}
		place, err := s.repo.GetPlace(ctx, ep.PlaceID, true)
		if err != nil {
			return nil, apperror.NewAppError(apperror.ErrCodeInvalidEndpoint, "地点不存在或未发布")
		}
		if place.CampusID != campusID {
			return nil, apperror.NewAppError(apperror.ErrCodeInvalidEndpoint, "起终点不属于当前校区")
		}
		if ep.EntranceID > 0 {
			for i := range place.Entrances {
				if place.Entrances[i].ID == ep.EntranceID {
					e := place.Entrances[i]
					return []endpointCandidate{{point: campusmapDB.GeoPoint{Latitude: e.Latitude, Longitude: e.Longitude}, entrance: &e}}, nil
				}
			}
			return nil, apperror.NewAppError(apperror.ErrCodeInvalidEndpoint, "指定入口不存在")
		}
		candidates := make([]endpointCandidate, 0, len(place.Entrances))
		for i := range place.Entrances {
			e := place.Entrances[i]
			candidates = append(candidates, endpointCandidate{point: campusmapDB.GeoPoint{Latitude: e.Latitude, Longitude: e.Longitude}, entrance: &e})
		}
		if len(candidates) == 0 {
			candidates = append(candidates, endpointCandidate{point: campusmapDB.GeoPoint{Latitude: place.Latitude, Longitude: place.Longitude}})
		}
		return candidates, nil
	}
	p := campusmapDB.GeoPoint{Latitude: ep.Latitude, Longitude: ep.Longitude}
	if !validCoordinate(p) {
		return nil, apperror.NewAppError(apperror.ErrCodeInvalidEndpoint, "起终点坐标无效")
	}
	return []endpointCandidate{{point: p}}, nil
}

func (s *Service) gateOptions(ctx context.Context, campusID int) []GateOption {
	_, places, err := s.repo.ListPlaces(ctx, campusmapDB.PlaceFilter{CampusID: campusID, Status: campusmapDB.StatusPublished, Page: 1, Size: 500})
	if err != nil {
		return nil
	}
	result := make([]GateOption, 0)
	for _, p := range places {
		if !strings.Contains(p.Name, "门") && !strings.Contains(p.Category.Name, "校门") {
			continue
		}
		if len(p.Entrances) == 0 {
			result = append(result, GateOption{PlaceID: p.ID, Name: p.Name, Latitude: p.Latitude, Longitude: p.Longitude})
			continue
		}
		for _, e := range p.Entrances {
			result = append(result, GateOption{PlaceID: p.ID, EntranceID: e.ID, Name: p.Name + " · " + e.Name, Latitude: e.Latitude, Longitude: e.Longitude})
		}
	}
	return result
}

func (s *Service) PlanRoute(ctx context.Context, req RoutePlanRequest) (*RoutePlanVO, *OutsideCampusData, *apperror.AppError) {
	campus, err := s.repo.GetCampus(ctx, req.CampusID, true)
	if err != nil {
		return nil, nil, apperror.NewAppError(apperror.ErrCodeInvalidEndpoint, "校区不存在或未发布")
	}
	fromCandidates, appErr := s.resolveEndpoint(ctx, req.CampusID, req.From)
	if appErr != nil {
		return nil, nil, appErr
	}
	toCandidates, appErr := s.resolveEndpoint(ctx, req.CampusID, req.To)
	if appErr != nil {
		return nil, nil, appErr
	}
	if len(campus.Boundary) >= 3 {
		fromInsideCampus := pointInPolygon(fromCandidates[0].point, campus.Boundary)
		if req.From.Type == "current" {
			fromInsideCampus = pointInPolygonWithTolerance(fromCandidates[0].point, campus.Boundary, currentLocationBoundaryToleranceMeters)
		}
		if (req.From.Type == "current" || req.From.Type == "point") && !fromInsideCampus {
			return nil, &OutsideCampusData{Gates: s.gateOptions(ctx, req.CampusID)}, apperror.NewAppError(apperror.ErrCodeOutsideCampus, "当前位置在校区外，请选择校门作为起点")
		}
		if (req.To.Type == "current" || req.To.Type == "point") && !pointInPolygon(toCandidates[0].point, campus.Boundary) {
			return nil, nil, apperror.NewAppError(apperror.ErrCodeInvalidEndpoint, "终点必须位于校区范围内")
		}
	}
	type pair struct {
		from, to endpointCandidate
	}
	pairs := make([]pair, 0, len(fromCandidates)*len(toCandidates))
	for _, f := range fromCandidates {
		for _, t := range toCandidates {
			pairs = append(pairs, pair{from: f, to: t})
		}
	}
	engine := s.cfg.RouteEngine
	if engine == "tencent" && s.cfg.RequireBenchmarkApproval {
		report, reportErr := s.BenchmarkReport(ctx, req.CampusID)
		if reportErr != nil || !report.Accepted {
			return nil, nil, apperror.NewAppError(apperror.ErrCodeRouteUnavailable, "腾讯路线尚未通过 20 条校园基准路线验收")
		}
	}
	var nodes []campusmapDB.RouteNode
	var edges []campusmapDB.RouteEdge
	if engine == "astar" {
		_, nodes, edges, err = s.repo.PublishedGraph(ctx, req.CampusID)
		if err != nil {
			return nil, nil, apperror.NewAppError(apperror.ErrCodeRouteUnavailable, "当前校区尚未发布可用路网")
		}
	}
	var best *RoutePlanVO
	var bestFrom, bestTo *campusmapDB.Entrance
	var lastRouteErr error
	for _, candidate := range pairs {
		var plan *RoutePlanVO
		var routeErr error
		switch engine {
		case "tencent":
			plan, routeErr = s.tencent.Walking(ctx, candidate.from.point, candidate.to.point)
		case "astar":
			plan, routeErr = s.astar.Plan(nodes, edges, candidate.from.point, candidate.to.point)
		default:
			return nil, nil, apperror.NewAppError(apperror.ErrCodeRouteUnavailable, "路线引擎尚未通过基准测试")
		}
		if routeErr != nil {
			lastRouteErr = routeErr
			continue
		}
		if best == nil || plan.DistanceMeters < best.DistanceMeters {
			best = plan
			bestFrom = candidate.from.entrance
			bestTo = candidate.to.entrance
		}
	}
	if best == nil {
		if engine == "tencent" && lastRouteErr != nil {
			return nil, nil, apperror.NewAppError(apperror.ErrCodeRouteUnavailable, fmt.Sprintf("腾讯步行路线暂不可用：%v", lastRouteErr))
		}
		return nil, nil, apperror.NewAppError(apperror.ErrCodeRouteUnavailable, "暂时无法规划这条校内路线")
	}
	best.FromEntrance = bestFrom
	best.ToEntrance = bestTo
	return best, nil, nil
}

func validateStatus(status string) string {
	if status == campusmapDB.StatusPublished {
		return status
	}
	return campusmapDB.StatusDraft
}
func (s *Service) SaveCampus(ctx context.Context, row *campusmapDB.Campus) error {
	row.Code = strings.TrimSpace(row.Code)
	row.Name = strings.TrimSpace(row.Name)
	row.Status = validateStatus(row.Status)
	if row.Code == "" || row.Name == "" {
		return fmt.Errorf("校区编码和名称不能为空")
	}
	if !validCoordinate(campusmapDB.GeoPoint{Latitude: row.CenterLatitude, Longitude: row.CenterLongitude}) {
		return fmt.Errorf("校区中心点坐标无效")
	}
	if row.Status == campusmapDB.StatusPublished && len(row.Boundary) < 3 {
		return fmt.Errorf("发布校区前必须绘制完整校区边界")
	}
	for _, point := range row.Boundary {
		if !validCoordinate(point) {
			return fmt.Errorf("校区边界包含无效坐标")
		}
	}
	if row.OverlayOpacity <= 0 || row.OverlayOpacity > 1 {
		row.OverlayOpacity = .8
	}
	return s.repo.SaveCampus(ctx, row)
}
func (s *Service) SaveCategory(ctx context.Context, row *campusmapDB.Category) error {
	row.Name = strings.TrimSpace(row.Name)
	row.Status = validateStatus(row.Status)
	if row.Name == "" {
		return fmt.Errorf("分类名称不能为空")
	}
	return s.repo.SaveCategory(ctx, row)
}
func (s *Service) SavePlace(ctx context.Context, row *campusmapDB.Place) error {
	row.Name = strings.TrimSpace(row.Name)
	row.Status = validateStatus(row.Status)
	if row.CampusID <= 0 || row.CategoryID <= 0 || row.Name == "" {
		return fmt.Errorf("校区、分类和地点名称不能为空")
	}
	if row.Status == campusmapDB.StatusPublished && !validCoordinate(campusmapDB.GeoPoint{Latitude: row.Latitude, Longitude: row.Longitude}) {
		return fmt.Errorf("发布地点前必须设置有效坐标")
	}
	primary := false
	for i := range row.Entrances {
		if !validCoordinate(campusmapDB.GeoPoint{Latitude: row.Entrances[i].Latitude, Longitude: row.Entrances[i].Longitude}) {
			return fmt.Errorf("入口“%s”的坐标无效", row.Entrances[i].Name)
		}
		if row.Entrances[i].Name == "" {
			row.Entrances[i].Name = fmt.Sprintf("入口%d", i+1)
		}
		if row.Entrances[i].IsPrimary && !primary {
			primary = true
		} else if row.Entrances[i].IsPrimary {
			row.Entrances[i].IsPrimary = false
		}
	}
	if len(row.Entrances) > 0 && !primary {
		row.Entrances[0].IsPrimary = true
	}
	return s.repo.SavePlace(ctx, row)
}
func (s *Service) ImportPlaces(ctx context.Context, rows []campusmapDB.Place) (int, error) {
	for i := range rows {
		rows[i].ID = 0
		rows[i].Status = validateStatus(rows[i].Status)
		if rows[i].CampusID <= 0 || rows[i].CategoryID <= 0 || strings.TrimSpace(rows[i].Name) == "" {
			return 0, fmt.Errorf("第 %d 行缺少校区、分类或地点名称", i+1)
		}
		if rows[i].Status == campusmapDB.StatusPublished && !validCoordinate(campusmapDB.GeoPoint{Latitude: rows[i].Latitude, Longitude: rows[i].Longitude}) {
			return 0, fmt.Errorf("第 %d 行发布状态地点缺少有效坐标", i+1)
		}
	}
	if err := s.repo.BatchCreatePlaces(ctx, rows); err != nil {
		return 0, err
	}
	return len(rows), nil
}

func (s *Service) SaveEdge(ctx context.Context, row *campusmapDB.RouteEdge) error {
	if len(row.Geometry) < 2 {
		return fmt.Errorf("道路至少需要两个坐标点")
	}
	row.LengthMeters = polylineLength(row.Geometry)
	return s.repo.SaveEdge(ctx, row)
}
func (s *Service) ValidateGraph(ctx context.Context, graphID int) (*GraphValidationVO, error) {
	graph, err := s.repo.GetGraph(ctx, graphID)
	if err != nil {
		return nil, err
	}
	nodes, err := s.repo.ListNodes(ctx, graphID)
	if err != nil {
		return nil, err
	}
	edges, err := s.repo.ListEdges(ctx, graphID)
	if err != nil {
		return nil, err
	}
	issues := campusmapDB.ValidateGraph(nodes, edges)
	campus, err := s.repo.GetCampus(ctx, graph.CampusID, false)
	if err != nil {
		return nil, err
	}
	if len(campus.Boundary) >= 3 {
		for _, node := range nodes {
			if node.Enabled && !pointInPolygon(campusmapDB.GeoPoint{Latitude: node.Latitude, Longitude: node.Longitude}, campus.Boundary) {
				issues = append(issues, fmt.Sprintf("节点 %d 超出校区边界", node.ID))
			}
		}
		for _, edge := range edges {
			if !edge.Enabled {
				continue
			}
			for _, point := range edge.Geometry {
				if !pointInPolygon(point, campus.Boundary) {
					issues = append(issues, fmt.Sprintf("边 %d 的折线超出校区边界", edge.ID))
					break
				}
			}
		}
	}
	_, places, err := s.repo.ListPlaces(ctx, campusmapDB.PlaceFilter{CampusID: graph.CampusID, Status: campusmapDB.StatusPublished, Page: 1, Size: 500})
	if err != nil {
		return nil, err
	}
	routeGraph := buildRouteGraph(nodes, edges)
	enabledNodes := make(map[int]bool, len(routeGraph.nodes))
	for id := range routeGraph.nodes {
		enabledNodes[id] = true
	}
	for _, place := range places {
		if len(place.Entrances) == 0 {
			if _, snapErr := routeGraph.snapCandidates(campusmapDB.GeoPoint{Latitude: place.Latitude, Longitude: place.Longitude}, true); snapErr != nil {
				issues = append(issues, fmt.Sprintf("地点“%s”未连接到可通行路网", place.Name))
			}
			continue
		}
		for _, entrance := range place.Entrances {
			if entrance.GraphNodeID != nil {
				if !enabledNodes[*entrance.GraphNodeID] {
					issues = append(issues, fmt.Sprintf("地点“%s”的入口“%s”关联了不存在或停用的节点", place.Name, entrance.Name))
				}
				continue
			}
			if _, snapErr := routeGraph.snapCandidates(campusmapDB.GeoPoint{Latitude: entrance.Latitude, Longitude: entrance.Longitude}, true); snapErr != nil {
				issues = append(issues, fmt.Sprintf("地点“%s”的入口“%s”距离可通行路网超过 %.0f 米", place.Name, entrance.Name, maxRouteSnapMeters))
			}
		}
	}
	return &GraphValidationVO{Valid: len(issues) == 0, Issues: issues}, nil
}
func (s *Service) PublishGraph(ctx context.Context, graphID int) error {
	validation, err := s.ValidateGraph(ctx, graphID)
	if err != nil {
		return err
	}
	if !validation.Valid {
		return fmt.Errorf("路网校验未通过: %s", strings.Join(validation.Issues, "；"))
	}
	return s.repo.PublishGraph(ctx, graphID)
}

func (s *Service) RunBenchmark(ctx context.Context, id int) (*campusmapDB.RouteBenchmark, error) {
	row, err := s.repo.GetBenchmark(ctx, id)
	if err != nil {
		return nil, err
	}
	plan, err := s.tencent.Walking(ctx, row.FromPoint, row.ToPoint)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	row.ResultPath = plan.Polyline
	row.DistanceMeters = plan.DistanceMeters
	row.DurationSeconds = plan.DurationSeconds
	row.LastRunAt = &now
	row.Verdict = "pending"
	if err := s.repo.SaveBenchmark(ctx, row); err != nil {
		return nil, err
	}
	return row, nil
}
func (s *Service) BenchmarkReport(ctx context.Context, campusID int) (*BenchmarkReportVO, error) {
	rows, err := s.repo.ListBenchmarks(ctx, campusID)
	if err != nil {
		return nil, err
	}
	r := &BenchmarkReportVO{Total: len(rows), PassTarget: 18, DetourLimit: 2}
	for _, row := range rows {
		switch row.Verdict {
		case "passed":
			r.Passed++
		case "detour":
			r.Detours++
		case "impassable":
			r.Impassable++
		default:
			r.Pending++
		}
	}
	r.Accepted = r.Total >= 20 && r.Passed >= 18 && r.Detours <= 2 && r.Impassable == 0 && r.Pending == 0
	return r, nil
}
