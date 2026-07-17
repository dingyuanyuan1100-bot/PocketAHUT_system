package campusmap

import (
	"context"
	"fmt"
	"strings"

	"github.com/domye/campus/config"
	campusmapDB "github.com/domye/campus/storage/database/campusmap"
)

type Service struct {
	repo *campusmapDB.Repo
	cfg  config.CampusMapConfig
}

func NewService(cfg config.CampusMapConfig, repo *campusmapDB.Repo) *Service {
	return &Service{repo: repo, cfg: cfg}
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
	return &BootstrapVO{Campuses: campuses, Categories: categories, DefaultCampusID: defaultID}, nil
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

