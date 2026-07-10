package service

import (
	"context"
	"fmt"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/storage/database"
	canteenDB "github.com/domye/campus/storage/database/canteen"
	"github.com/domye/campus/types"
	"gorm.io/gorm"
)

const (
	cacheTTLWindows    = 5 * time.Minute
	cacheTTLCategories = 5 * time.Minute
	cacheTTLDishes     = 2 * time.Minute
	cacheTTLCompare    = 2 * time.Minute
)

// dishRow 菜品查询中间行（含关联名称字段）
type dishRow struct {
	canteenDB.Dish
	WindowName   string `json:"window_name"`
	CategoryName string `json:"category_name"`
	CanteenID    int    `json:"canteen_id"`
}

// toDishVO 将 dishRow 转换为 DishVO，isLowest 标记是否为当前页最低价
func toDishVO(r dishRow, isLowest bool) types.DishVO {
	return types.DishVO{
		ID:           r.ID,
		WindowID:     r.WindowID,
		CategoryID:   r.CategoryID,
		Name:         r.Name,
		Price:        r.Price,
		OriginPrice:  r.OriginPrice,
		Status:       r.Status,
		Tags:         common.StringValue(r.Tags),
		CanteenName:  canteenDB.CanteenNames[r.CanteenID],
		WindowName:   r.WindowName,
		CategoryName: r.CategoryName,
		IsLowest:     isLowest,
	}
}

type CanteenService struct {
	db *gorm.DB
}

func NewCanteenService() *CanteenService {
	return &CanteenService{db: database.GetDB()}
}

// ---------- 缓存失效 ----------

// invalidateCache 清除指定的 Redis 缓存前缀
// 调用方按需传入多个前缀（如 "cache:canteen:windows"、"cache:canteen:dishes" 等）
func (s *CanteenService) invalidateCache(prefixes ...string) {
	if !common.RedisEnabled || common.RDB == nil {
		return
	}
	ctx := context.Background()
	for _, p := range prefixes {
		_ = common.RedisDelByPrefix(ctx, p)
	}
}

// ---------- 窗口 CRUD ----------

func (s *CanteenService) ListWindows(q *types.WindowQuery) (*types.PaginatedRows, error) {
	cacheKeyStr := common.CacheKeyCanteenWindows(common.CacheKey("windows", q))
	ctx := context.Background()
	var cached types.PaginatedRows
	if common.CacheGetJSON(ctx, cacheKeyStr, &cached) {
		return &cached, nil
	}

	query := s.db.Model(&canteenDB.Window{})
	if q.CampusID > 0 {
		query = query.Where("campus_id = ?", q.CampusID)
	}
	if q.CanteenID > 0 {
		query = query.Where("canteen_id = ?", q.CanteenID)
	}
	if q.Keyword != "" {
		query = query.Where("name ILIKE ?", "%"+q.Keyword+"%")
	}
	var total int64
	query.Count(&total)

	var list []canteenDB.Window
	query.Order("id asc").Offset((q.Page - 1) * q.Size).Limit(q.Size).Find(&list)

	result := &types.PaginatedRows{Total: total, Rows: list}
	common.CacheSetJSON(ctx, cacheKeyStr, result, cacheTTLWindows)
	return result, nil
}

func (s *CanteenService) CreateWindow(w *canteenDB.Window) error {
	if err := s.db.Create(w).Error; err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:windows")
	return nil
}

func (s *CanteenService) UpdateWindow(id int, data map[string]any) error {
	if err := s.db.Model(&canteenDB.Window{}).Where("id = ?", id).Updates(data).Error; err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:windows")
	return nil
}

func (s *CanteenService) DeleteWindow(id int) error {
	if err := s.db.Delete(&canteenDB.Window{}, id).Error; err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:windows")
	return nil
}

// ---------- 分类 CRUD ----------

func (s *CanteenService) ListCategories() ([]canteenDB.DishCategory, error) {
	ctx := context.Background()
	cacheKeyStr := common.CacheKeyCanteenCategories()
	var cached []canteenDB.DishCategory
	if common.CacheGetJSON(ctx, cacheKeyStr, &cached) {
		return cached, nil
	}

	var list []canteenDB.DishCategory
	err := s.db.Order("sort_order asc, id asc").Find(&list).Error
	if err != nil {
		return nil, err
	}
	common.CacheSetJSON(ctx, cacheKeyStr, list, cacheTTLCategories)
	return list, nil
}

func (s *CanteenService) CreateCategory(c *canteenDB.DishCategory) error {
	if err := s.db.Create(c).Error; err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:categories")
	return nil
}

func (s *CanteenService) UpdateCategory(id int, data map[string]any) error {
	if err := s.db.Model(&canteenDB.DishCategory{}).Where("id = ?", id).Updates(data).Error; err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:categories")
	return nil
}

func (s *CanteenService) DeleteCategory(id int) error {
	if err := s.db.Delete(&canteenDB.DishCategory{}, id).Error; err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:categories")
	return nil
}

// ---------- 菜品 CRUD + 多条件查询 ----------

// buildDishFilter 构建菜品查询的 WHERE 条件（不指定 Select/JOIN，用于 count 和 data 复用）
func (s *CanteenService) buildDishFilter(tx *gorm.DB, q *types.DishQuery) *gorm.DB {
	if q.CampusID > 0 {
		tx = tx.Where("windows.campus_id = ?", q.CampusID)
	}
	if q.CanteenID > 0 {
		tx = tx.Where("windows.canteen_id = ?", q.CanteenID)
	}
	if q.WindowID > 0 {
		tx = tx.Where("dishes.window_id = ?", q.WindowID)
	}
	if q.CategoryID > 0 {
		tx = tx.Where("dishes.category_id = ?", q.CategoryID)
	}
	if q.Keyword != "" {
		tx = tx.Where("dishes.name ILIKE ?", "%"+q.Keyword+"%")
	}
	if q.PriceMin > 0 {
		tx = tx.Where("dishes.price >= ?", q.PriceMin)
	}
	if q.PriceMax > 0 {
		tx = tx.Where("dishes.price <= ?", q.PriceMax)
	}
	if q.Status > 0 {
		tx = tx.Where("dishes.status = ?", q.Status)
	}
	return tx
}

func (s *CanteenService) ListDishes(q *types.DishQuery) (*types.PaginatedRows, error) {
	ctx := context.Background()
	cacheKeyStr := common.CacheKeyCanteenDishes(common.CacheKey("dishes", q))
	var cached types.PaginatedRows
	if common.CacheGetJSON(ctx, cacheKeyStr, &cached) {
		return &cached, nil
	}

	// count 仅需 JOIN windows（用于 campus_id/canteen_id 过滤），无需 dish_categories
	countQuery := s.db.Table("dishes").
		Joins("LEFT JOIN windows ON windows.id = dishes.window_id")
	countQuery = s.buildDishFilter(countQuery, q)

	var total int64
	countQuery.Count(&total)

	// data 查询需要完整 JOIN 获取关联名称
	dataQuery := s.db.Table("dishes").
		Select(`dishes.*, windows.name as window_name, windows.canteen_id,
			dish_categories.name as category_name`).
		Joins("LEFT JOIN windows ON windows.id = dishes.window_id").
		Joins("LEFT JOIN dish_categories ON dish_categories.id = dishes.category_id")
	dataQuery = s.buildDishFilter(dataQuery, q)

	var tmp []dishRow
	dataQuery.Order("dishes.id asc").Offset((q.Page - 1) * q.Size).Limit(q.Size).Scan(&tmp)

	rows := make([]types.DishVO, 0, len(tmp))
	for _, r := range tmp {
		rows = append(rows, toDishVO(r, false))
	}

	result := &types.PaginatedRows{Total: total, Rows: rows}
	common.CacheSetJSON(ctx, cacheKeyStr, result, cacheTTLDishes)
	return result, nil
}

func (s *CanteenService) CreateDish(d *canteenDB.Dish) error {
	if err := s.db.Create(d).Error; err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:dishes", "cache:canteen:compare")
	return nil
}

// BatchCreateDishes 批量导入菜品（同窗口）
func (s *CanteenService) BatchCreateDishes(req *types.BatchCreateDishRequest) (int, error) {
	dishes := make([]canteenDB.Dish, len(req.Dishes))
	for i, item := range req.Dishes {
		dishes[i] = canteenDB.Dish{
			WindowID:    req.WindowID,
			CategoryID:  item.CategoryID,
			Name:        item.Name,
			Price:       item.Price,
			OriginPrice: item.OriginPrice,
			Tags:        common.StringPtr(item.Tags),
			Status:      1,
		}
	}
	if err := s.db.CreateInBatches(dishes, 100).Error; err != nil {
		return 0, err
	}
	s.invalidateCache("cache:canteen:dishes", "cache:canteen:compare")
	return len(dishes), nil
}

func (s *CanteenService) UpdateDish(id int, data map[string]any) error {
	if err := s.db.Model(&canteenDB.Dish{}).Where("id = ?", id).Updates(data).Error; err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:dishes", "cache:canteen:compare")
	return nil
}

func (s *CanteenService) DeleteDish(id int) error {
	if err := s.db.Delete(&canteenDB.Dish{}, id).Error; err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:dishes", "cache:canteen:compare")
	return nil
}

// ---------- 比价 ----------

// buildCompareFilter 构建比价 WHERE 条件
func (s *CanteenService) buildCompareFilter(tx *gorm.DB, q *types.CompareQuery) *gorm.DB {
	tx = tx.Where("dishes.status = 1")
	if q.CampusID > 0 {
		tx = tx.Where("windows.campus_id = ?", q.CampusID)
	}
	if q.CanteenID > 0 {
		tx = tx.Where("windows.canteen_id = ?", q.CanteenID)
	}
	if q.CategoryID > 0 {
		tx = tx.Where("dishes.category_id = ?", q.CategoryID)
	}
	if q.Keyword != "" {
		tx = tx.Where("dishes.name ILIKE ?", "%"+q.Keyword+"%")
	}
	return tx
}

func (s *CanteenService) Compare(q *types.CompareQuery) (*types.CompareResponse, error) {
	ctx := context.Background()
	cacheKeyStr := common.CacheKeyCanteenCompare(common.CacheKey("compare", q))
	var cached types.CompareResponse
	if common.CacheGetJSON(ctx, cacheKeyStr, &cached) {
		return &cached, nil
	}

	page := q.Page
	if page < 1 {
		page = 1
	}
	size := q.Size
	if size < 1 {
		size = 20
	}

	order := "dishes.price asc"
	if q.Sort == "desc" {
		order = "dishes.price desc"
	}

	// 1. 聚合统计 + 总数（合并为一次查询，比分开 count 少一次 JOIN）
	type statsRow struct {
		Count    int64   `gorm:"column:count"`
		MinPrice float64 `gorm:"column:min_price"`
		MaxPrice float64 `gorm:"column:max_price"`
	}
	var sr statsRow
	if err := s.db.Table("dishes").
		Select(`COUNT(*) as count,
			COALESCE(MIN(dishes.price),0) as min_price,
			COALESCE(MAX(dishes.price),0) as max_price`).
		Joins("LEFT JOIN windows ON windows.id = dishes.window_id").
		Scopes(func(tx *gorm.DB) *gorm.DB { return s.buildCompareFilter(tx, q) }).
		Scan(&sr).Error; err != nil {
		return nil, fmt.Errorf("查询比价聚合失败: %w", err)
	}

	// 2. 分页数据
	var tmp []dishRow
	if err := s.db.Table("dishes").
		Select(`dishes.*, windows.name as window_name, windows.canteen_id,
			dish_categories.name as category_name`).
		Joins("LEFT JOIN windows ON windows.id = dishes.window_id").
		Joins("LEFT JOIN dish_categories ON dish_categories.id = dishes.category_id").
		Scopes(func(tx *gorm.DB) *gorm.DB { return s.buildCompareFilter(tx, q) }).
		Order(order).
		Offset((page - 1) * size).
		Limit(size).
		Scan(&tmp).Error; err != nil {
		return nil, fmt.Errorf("查询比价数据失败: %w", err)
	}

	stats := types.CompareStats{
		Count:    int(sr.Count),
		MinPrice: sr.MinPrice,
		MaxPrice: sr.MaxPrice,
	}

	// 当前页标记最低价
	rows := make([]types.DishVO, len(tmp))
	for i, r := range tmp {
		rows[i] = toDishVO(r, r.Price == stats.MinPrice)
	}

	result := &types.CompareResponse{Items: rows, Total: sr.Count, Stats: stats}
	common.CacheSetJSON(ctx, cacheKeyStr, result, cacheTTLCompare)
	return result, nil
}
