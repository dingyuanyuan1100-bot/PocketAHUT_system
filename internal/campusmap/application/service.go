package application

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/dbutil"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/pkg/password"
	campusmapDB "github.com/domye/campus/storage/database/campusmap"
	campusmapCache "github.com/domye/campus/storage/redis/campusmap"
)

// 缓存 TTL 常量
const (
	cacheTTLBootstrap = 10 * time.Minute
	cacheTTLPlaces    = 5 * time.Minute
	cacheTTLPlace     = 10 * time.Minute
	cacheTTLTrending  = 5 * time.Minute
)

// Service 校园地图业务逻辑层
type Service struct {
	dbRepo    campusmapDB.RepoInterface
	cacheRepo campusmapCache.CacheRepoInterface
}

func NewService(dbRepo campusmapDB.RepoInterface, cacheRepo campusmapCache.CacheRepoInterface) *Service {
	return &Service{dbRepo: dbRepo, cacheRepo: cacheRepo}
}

// paramsHash 将参数序列化为 MD5 缓存键后缀
func paramsHash(params any) string {
	b, _ := json.Marshal(params)
	return password.MD5Hash(string(b))
}

// invalidateCache 批量失效缓存，失败仅记录 warn 日志
func (s *Service) invalidateCache(ctx context.Context, prefixes ...string) {
	for _, p := range prefixes {
		if err := s.cacheRepo.InvalidateByPrefix(ctx, p); err != nil {
			logger.SysError("校园地图缓存失效失败 prefix=" + p + ": " + err.Error())
		}
	}
}

// Bootstrap 返回前端初始化所需数据（当前仅返回已发布的分类列表）
func (s *Service) Bootstrap(ctx context.Context) (*BootstrapVO, error) {
	// 尝试读缓存
	var vo BootstrapVO
	if err := s.cacheRepo.GetBootstrap(ctx, &vo); err == nil {
		return &vo, nil
	}
	// 缓存 miss → 查 DB
	categories, err := s.dbRepo.ListCategories(ctx, true)
	if err != nil {
		return nil, err
	}
	vos := make([]CategoryVO, len(categories))
	for i, c := range categories {
		vos[i] = toCategoryVO(c)
	}
	vo = BootstrapVO{Categories: vos}
	// 回填缓存；失败仅记录日志，不影响主流程返回。
	if err := s.cacheRepo.SetBootstrap(ctx, vo, cacheTTLBootstrap); err != nil {
		logger.SysError("写入导航页缓存失败: " + err.Error())
	}
	return &vo, nil
}

// toPlaceSummary 将 Place 模型转换为前端使用的摘要 VO
func toPlaceSummary(p campusmapDB.Place) PlaceSummaryVO {
	aliases := p.Aliases
	if aliases == nil {
		aliases = []string{}
	}
	return PlaceSummaryVO{
		ID: p.ID, CampusID: p.CampusID, CategoryID: p.CategoryID,
		CategoryName: p.Category.Name, CategoryIcon: p.Category.Icon,
		CategoryColor: p.Category.Color, Name: p.Name, Aliases: aliases,
		Description: p.Description, Latitude: p.Latitude, Longitude: p.Longitude,
		CoverURL: p.ImageURL,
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
	// 尝试读缓存
	cacheKey := paramsHash(f)
	var cached PlaceListVO
	if err := s.cacheRepo.GetPlaces(ctx, cacheKey, &cached); err == nil {
		return &cached, nil
	}
	// 缓存 miss → 查 DB
	dbFilter := campusmapDB.PlaceFilter{
		CampusID: f.CampusID, CategoryID: f.CategoryID, Keyword: f.Keyword,
		Status: f.Status, Page: f.Page, Size: f.Size,
		MinLat: f.MinLat, MaxLat: f.MaxLat, MinLng: f.MinLng, MaxLng: f.MaxLng,
	}
	total, rows, err := s.dbRepo.ListPlaces(ctx, dbFilter)
	if err != nil {
		return nil, err
	}
	out := make([]PlaceSummaryVO, len(rows))
	for i, row := range rows {
		out[i] = toPlaceSummary(row)
	}
	vo := &PlaceListVO{Total: total, Rows: out}
	// 回填缓存；失败仅记录日志，不影响主流程返回。
	if err := s.cacheRepo.SetPlaces(ctx, cacheKey, vo, cacheTTLPlaces); err != nil {
		logger.SysError("写入地点列表缓存失败: " + err.Error())
	}
	return vo, nil
}

// GetPlaceByID 获取单个地点详情（按是否公开决定筛选已发布）
func (s *Service) GetPlaceByID(ctx context.Context, id int, public bool) (*campusmapDB.Place, error) {
	// 仅公开查询使用缓存；管理端查询始终读 DB
	if public {
		var cached campusmapDB.Place
		if err := s.cacheRepo.GetPlace(ctx, id, &cached); err == nil {
			return &cached, nil
		}
	}
	row, err := s.dbRepo.GetPlace(ctx, id, public)
	if err != nil {
		if dbutil.IsNotFound(err) {
			// 保留公开/管理端各自的既有提示：公开查询受「未发布」过滤影响，管理端不受。
			if public {
				return nil, apperror.NewAppError(apperror.ErrCodeNotFound, "地点不存在或未发布")
			}
			return nil, apperror.NewAppError(apperror.ErrCodeNotFound, "地点不存在")
		}
		return nil, apperror.WrapAppError(apperror.ErrCodeDBError, "校园地图数据操作失败", err)
	}
	if public {
		if err := s.cacheRepo.SetPlace(ctx, id, row, cacheTTLPlace); err != nil {
			logger.SysError("写入地点详情缓存失败: " + err.Error())
		}
	}
	return row, nil
}

// Trending 获取热门地点列表
func (s *Service) Trending(ctx context.Context, campusID, limit int) ([]PlaceSummaryVO, error) {
	// 尝试读缓存
	var cached []PlaceSummaryVO
	if err := s.cacheRepo.GetTrending(ctx, campusID, &cached); err == nil {
		return cached, nil
	}
	// 缓存 miss → 查 DB
	rows, err := s.dbRepo.Trending(ctx, campusID, limit)
	if err != nil {
		return nil, err
	}
	out := make([]PlaceSummaryVO, len(rows))
	for i, row := range rows {
		out[i] = toPlaceSummary(row)
	}
	// 回填缓存；失败仅记录日志，不影响主流程返回。
	if err := s.cacheRepo.SetTrending(ctx, campusID, out, cacheTTLTrending); err != nil {
		logger.SysError("写入热门地点缓存失败: " + err.Error())
	}
	return out, nil
}

// ListCategories 获取分类列表（全部）
func (s *Service) ListCategories(ctx context.Context) ([]CategoryVO, error) {
	rows, err := s.dbRepo.ListCategories(ctx, false)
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
	if err := s.dbRepo.SaveCategory(ctx, row); err != nil {
		return nil, err
	}
	// 失效 Bootstrap 缓存（分类变更影响前端初始化数据）
	s.invalidateCache(ctx, campusmapCache.CacheKeyBootstrap)
	vo := toCategoryVO(*row)
	return &vo, nil
}

// DeleteCategory 删除分类
func (s *Service) DeleteCategory(ctx context.Context, id int) error {
	if err := s.dbRepo.DeleteCategory(ctx, id); err != nil {
		return err
	}
	s.invalidateCache(ctx, campusmapCache.CacheKeyBootstrap)
	return nil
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
	if err := s.dbRepo.SavePlace(ctx, row); err != nil {
		return nil, err
	}
	// 失效所有地点相关缓存
	s.invalidateCache(ctx, campusmapCache.CacheKeyPlaces, campusmapCache.CacheKeyPlace, campusmapCache.CacheKeyTrending)
	return row, nil
}

// DeletePlace 删除地点
func (s *Service) DeletePlace(ctx context.Context, id int) error {
	if err := s.dbRepo.DeletePlace(ctx, id); err != nil {
		return err
	}
	s.invalidateCache(ctx, campusmapCache.CacheKeyPlaces, campusmapCache.CacheKeyPlace, campusmapCache.CacheKeyTrending)
	return nil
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
