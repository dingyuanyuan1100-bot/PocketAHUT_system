package campusmap

import (
	"context"
	"strings"

	"github.com/domye/campus/pkg/apperror"
	campusmapDB "github.com/domye/campus/storage/database/campusmap"
)

// Service 校园地图业务逻辑层
type Service struct {
	repo *campusmapDB.Repo
}

func NewService(repo *campusmapDB.Repo) *Service {
	return &Service{repo: repo}
}

// Bootstrap 返回前端初始化所需数据（当前仅返回已发布的分类列表）
func (s *Service) Bootstrap(ctx context.Context) (*BootstrapVO, error) {
	categories, err := s.repo.ListCategories(ctx, true)
	if err != nil {
		return nil, err
	}
	return &BootstrapVO{Categories: categories}, nil
}

// toPlaceSummary 将 Place 模型转换为前端使用的摘要 VO
func toPlaceSummary(p campusmapDB.Place) PlaceSummaryVO {
	return PlaceSummaryVO{ID: p.ID, CampusID: p.CampusID, CategoryID: p.CategoryID, CategoryName: p.Category.Name, CategoryIcon: p.Category.Icon, CategoryColor: p.Category.Color, Name: p.Name, Aliases: p.Aliases, Description: p.Description, Latitude: p.Latitude, Longitude: p.Longitude, CoverURL: p.ImageURL, ViewCount: p.ViewCount}
}

// ListPlaces 分页查询地点摘要列表
// public=true 时强制仅返回已发布的地点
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

// GetPlace 获取单个地点详情
func (s *Service) GetPlace(ctx context.Context, id int, public bool) (*campusmapDB.Place, error) {
	return s.repo.GetPlace(ctx, id, public)
}

// IncrementViews 增加地点浏览次数
func (s *Service) IncrementViews(ctx context.Context, id int) error {
	return s.repo.IncrementViews(ctx, id)
}

// Trending 获取热门地点列表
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

// ListCategories 获取分类列表（已发布/全部）
func (s *Service) ListCategories(ctx context.Context, publicOnly bool) ([]campusmapDB.Category, error) {
	return s.repo.ListCategories(ctx, publicOnly)
}

// DeleteCategory 删除分类
func (s *Service) DeleteCategory(ctx context.Context, id int) error {
	return s.repo.DeleteCategory(ctx, id)
}

// DeletePlace 删除地点
func (s *Service) DeletePlace(ctx context.Context, id int) error {
	return s.repo.DeletePlace(ctx, id)
}

// validateStatus 将状态值规范化：非 published 一律视为 draft
func validateStatus(status string) string {
	if status == campusmapDB.StatusPublished {
		return status
	}
	return campusmapDB.StatusDraft
}

// SaveCategory 保存分类，包含名称去空和状态校验
func (s *Service) SaveCategory(ctx context.Context, row *campusmapDB.Category) error {
	row.Name = strings.TrimSpace(row.Name)
	row.Status = validateStatus(row.Status)
	if row.Name == "" {
		return apperror.NewAppError(apperror.ErrCodeInvalidParam, "分类名称不能为空")
	}
	return s.repo.SaveCategory(ctx, row)
}

// SavePlace 保存地点，包含必填字段校验和坐标有效性检查
func (s *Service) SavePlace(ctx context.Context, row *campusmapDB.Place) error {
	row.Name = strings.TrimSpace(row.Name)
	row.Status = validateStatus(row.Status)
	if row.CampusID <= 0 || row.CategoryID <= 0 || row.Name == "" {
		return apperror.NewAppError(apperror.ErrCodeInvalidParam, "校区、分类和地点名称不能为空")
	}
	if row.Status == campusmapDB.StatusPublished && !validCoordinate(campusmapDB.GeoPoint{Latitude: row.Latitude, Longitude: row.Longitude}) {
		return apperror.NewAppError(apperror.ErrCodeInvalidParam, "发布地点前必须设置有效坐标")
	}
	return s.repo.SavePlace(ctx, row)
}

// validCoordinate 检查地理坐标是否有效（非空值且在正常范围内）
// 排除 (0,0) 这个最常见的未设置默认值
func validCoordinate(p campusmapDB.GeoPoint) bool {
	return p.Latitude >= -90 && p.Latitude <= 90 && p.Longitude >= -180 && p.Longitude <= 180 && (p.Latitude != 0 || p.Longitude != 0)
}
