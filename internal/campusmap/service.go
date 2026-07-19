package campusmap

import (
	"context"
	"fmt"
	"strings"

	campusmapDB "github.com/domye/campus/storage/database/campusmap"
)

type Service struct {
	repo *campusmapDB.Repo
}

func NewService(repo *campusmapDB.Repo) *Service {
	return &Service{repo: repo}
}

func (s *Service) Bootstrap(ctx context.Context) (*BootstrapVO, error) {
	categories, err := s.repo.ListCategories(ctx, true)
	if err != nil {
		return nil, err
	}
	return &BootstrapVO{Categories: categories}, nil
}

func toPlaceSummary(p campusmapDB.Place) PlaceSummaryVO {
	return PlaceSummaryVO{ID: p.ID, CampusID: p.CampusID, CategoryID: p.CategoryID, CategoryName: p.Category.Name, CategoryIcon: p.Category.Icon, CategoryColor: p.Category.Color, Name: p.Name, Aliases: p.Aliases, Description: p.Description, Latitude: p.Latitude, Longitude: p.Longitude, CoverURL: p.ImageURL, ViewCount: p.ViewCount}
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
