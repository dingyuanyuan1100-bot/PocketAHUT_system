package application

import (
	"context"
	"strings"

	"github.com/domye/campus/pkg/apperror"
	campusmapDB "github.com/domye/campus/storage/database/campusmap"
)

// Service 校园地图业务逻辑层
type Service struct {
	repo campusmapDB.RepoInterface
}

func NewService(repo campusmapDB.RepoInterface) *Service {
	return &Service{repo: repo}
}

// Bootstrap 返回前端初始化所需数据（当前仅返回已发布的分类列表）
func (s *Service) Bootstrap(ctx context.Context) (*BootstrapVO, error) {
	categories, err := s.repo.ListCategories(ctx, true)
	if err != nil {
		return nil, err
	}
	vos := make([]CategoryVO, len(categories))
	for i, c := range categories {
		vos[i] = toCategoryVO(c)
	}
	return &BootstrapVO{Categories: vos}, nil
}

// toPlaceSummary 将 Place 模型转换为前端使用的摘要 VO
func toPlaceSummary(p campusmapDB.Place) PlaceSummaryVO {
	return PlaceSummaryVO{
		ID: p.ID, CampusID: p.CampusID, CategoryID: p.CategoryID,
		CategoryName: p.Category.Name, CategoryIcon: p.Category.Icon,
		CategoryColor: p.Category.Color, Name: p.Name, Aliases: p.Aliases,
		Description: p.Description, Latitude: p.Latitude, Longitude: p.Longitude,
		CoverURL: p.ImageURL, ViewCount: p.ViewCount,
	}
}

// toCategoryVO 将 Category 模型转换为 VO
func toCategoryVO(c campusmapDB.Category) CategoryVO {
	return CategoryVO{
		ID: c.ID, Name: c.Name, Icon: c.Icon, Color: c.Color,
		SortOrder: c.SortOrder, Status: c.Status,
	}
}

// ListPlaces 分页查询地点摘要列表
// public=true 时强制仅返回已发布的地点
func (s *Service) ListPlaces(ctx context.Context, f PlaceFilter, public bool) (*PlaceListVO, error) {
	if public {
		f.Status = campusmapDB.StatusPublished
	}
	dbFilter := campusmapDB.PlaceFilter{
		CampusID: f.CampusID, CategoryID: f.CategoryID, Keyword: f.Keyword,
		Status: f.Status, Page: f.Page, Size: f.Size,
		MinLat: f.MinLat, MaxLat: f.MaxLat, MinLng: f.MinLng, MaxLng: f.MaxLng,
	}
	total, rows, err := s.repo.ListPlaces(ctx, dbFilter)
	if err != nil {
		return nil, err
	}
	out := make([]PlaceSummaryVO, len(rows))
	for i, row := range rows {
		out[i] = toPlaceSummary(row)
	}
	return &PlaceListVO{Total: total, Rows: out}, nil
}

// GetPlaceByID 获取单个地点详情（按是否公开决定筛选已发布）
func (s *Service) GetPlaceByID(ctx context.Context, id int, public bool) (*campusmapDB.Place, error) {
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

// ListCategories 获取分类列表（全部）
func (s *Service) ListCategories(ctx context.Context) ([]CategoryVO, error) {
	rows, err := s.repo.ListCategories(ctx, false)
	if err != nil {
		return nil, err
	}
	vos := make([]CategoryVO, len(rows))
	for i, r := range rows {
		vos[i] = toCategoryVO(r)
	}
	return vos, nil
}

// SaveCategory 保存分类，接受 DTO，内部转换为 DB 模型
func (s *Service) SaveCategory(ctx context.Context, req *SaveCategoryRequest) (*CategoryVO, error) {
	row := &campusmapDB.Category{
		Name:      strings.TrimSpace(req.Name),
		Icon:      req.Icon,
		Color:     req.Color,
		SortOrder: req.SortOrder,
		Status:    validateStatus(req.Status),
	}
	if req.ID > 0 {
		row.ID = req.ID
	}
	if row.Name == "" {
		return nil, apperror.NewAppError(apperror.ErrCodeInvalidParam, "分类名称不能为空")
	}
	if err := s.repo.SaveCategory(ctx, row); err != nil {
		return nil, err
	}
	vo := toCategoryVO(*row)
	return &vo, nil
}

// DeleteCategory 删除分类
func (s *Service) DeleteCategory(ctx context.Context, id int) error {
	return s.repo.DeleteCategory(ctx, id)
}

// SavePlace 保存地点，接受 DTO，内部转换为 DB 模型
func (s *Service) SavePlace(ctx context.Context, req *SavePlaceRequest) (*campusmapDB.Place, error) {
	row := &campusmapDB.Place{
		CampusID:    req.CampusID,
		CategoryID:  req.CategoryID,
		Name:        strings.TrimSpace(req.Name),
		Aliases:     req.Aliases,
		Description: req.Description,
		Latitude:    req.Latitude,
		Longitude:   req.Longitude,
		ImageURL:    req.ImageURL,
		Status:      validateStatus(req.Status),
	}
	if req.ID > 0 {
		row.ID = req.ID
	}
	if row.CampusID <= 0 || row.CategoryID <= 0 || row.Name == "" {
		return nil, apperror.NewAppError(apperror.ErrCodeInvalidParam, "校区、分类和地点名称不能为空")
	}
	if row.Status == campusmapDB.StatusPublished && !validCoordinate(campusmapDB.GeoPoint{Latitude: row.Latitude, Longitude: row.Longitude}) {
		return nil, apperror.NewAppError(apperror.ErrCodeInvalidParam, "发布地点前必须设置有效坐标")
	}
	if err := s.repo.SavePlace(ctx, row); err != nil {
		return nil, err
	}
	return row, nil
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

// validCoordinate 检查地理坐标是否有效
func validCoordinate(p campusmapDB.GeoPoint) bool {
	return p.Latitude >= -90 && p.Latitude <= 90 && p.Longitude >= -180 && p.Longitude <= 180 && (p.Latitude != 0 || p.Longitude != 0)
}
