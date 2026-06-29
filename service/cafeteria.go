package service

import (
	"context"
	"fmt"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/model"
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
	model.Dish
	WindowName   string `json:"window_name"`
	CategoryName string `json:"category_name"`
	CafeteriaID  int    `json:"cafeteria_id"`
}

type CafeteriaService struct {
	db *gorm.DB
}

func NewCafeteriaService() *CafeteriaService {
	return &CafeteriaService{db: model.GetDB()}
}

// ---------- 窗口 CRUD ----------

func (s *CafeteriaService) ListWindows(q *types.WindowQuery) (*types.PaginatedRows, error) {
	cacheKeyStr := common.CacheKeyCafeteriaWindows(cacheKey("windows", q))
	ctx := context.Background()
	var cached types.PaginatedRows
	if cacheGetJSON(ctx, cacheKeyStr, &cached) {
		return &cached, nil
	}

	query := s.db.Model(&model.Window{})
	if q.CampusID > 0 {
		query = query.Where("campus_id = ?", q.CampusID)
	}
	if q.CafeteriaID > 0 {
		query = query.Where("cafeteria_id = ?", q.CafeteriaID)
	}
	if q.Keyword != "" {
		query = query.Where("name ILIKE ?", "%"+q.Keyword+"%")
	}
	var total int64
	query.Count(&total)

	var list []model.Window
	query.Order("id asc").Offset((q.Page - 1) * q.Size).Limit(q.Size).Find(&list)

	result := &types.PaginatedRows{Total: total, Rows: list}
	cacheSetJSON(ctx, cacheKeyStr, result, cacheTTLWindows)
	return result, nil
}

func (s *CafeteriaService) CreateWindow(w *model.Window) error {
	return s.db.Create(w).Error
}

func (s *CafeteriaService) UpdateWindow(id int, data map[string]any) error {
	return s.db.Model(&model.Window{}).Where("id = ?", id).Updates(data).Error
}

func (s *CafeteriaService) DeleteWindow(id int) error {
	return s.db.Delete(&model.Window{}, id).Error
}

// ---------- 分类 CRUD ----------

func (s *CafeteriaService) ListCategories() ([]model.DishCategory, error) {
	ctx := context.Background()
	cacheKeyStr := common.CacheKeyCafeteriaCategories()
	var cached []model.DishCategory
	if cacheGetJSON(ctx, cacheKeyStr, &cached) {
		return cached, nil
	}

	var list []model.DishCategory
	err := s.db.Order("sort_order asc, id asc").Find(&list).Error
	if err != nil {
		return nil, err
	}
	cacheSetJSON(ctx, cacheKeyStr, list, cacheTTLCategories)
	return list, nil
}

func (s *CafeteriaService) CreateCategory(c *model.DishCategory) error {
	return s.db.Create(c).Error
}

func (s *CafeteriaService) UpdateCategory(id int, data map[string]any) error {
	return s.db.Model(&model.DishCategory{}).Where("id = ?", id).Updates(data).Error
}

func (s *CafeteriaService) DeleteCategory(id int) error {
	return s.db.Delete(&model.DishCategory{}, id).Error
}

// ---------- 菜品 CRUD + 多条件查询 ----------

// buildDishFilter 构建菜品查询的 WHERE 条件（不指定 Select/JOIN，用于 count 和 data 复用）
func (s *CafeteriaService) buildDishFilter(tx *gorm.DB, q *types.DishQuery) *gorm.DB {
	if q.CampusID > 0 {
		tx = tx.Where("windows.campus_id = ?", q.CampusID)
	}
	if q.CafeteriaID > 0 {
		tx = tx.Where("windows.cafeteria_id = ?", q.CafeteriaID)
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

func (s *CafeteriaService) ListDishes(q *types.DishQuery) (*types.PaginatedRows, error) {
	ctx := context.Background()
	cacheKeyStr := common.CacheKeyCafeteriaDishes(cacheKey("dishes", q))
	var cached types.PaginatedRows
	if cacheGetJSON(ctx, cacheKeyStr, &cached) {
		return &cached, nil
	}

	// count 仅需 JOIN windows（用于 campus_id/cafeteria_id 过滤），无需 dish_categories
	countQuery := s.db.Table("dishes").
		Joins("LEFT JOIN windows ON windows.id = dishes.window_id")
	countQuery = s.buildDishFilter(countQuery, q)

	var total int64
	countQuery.Count(&total)

	// data 查询需要完整 JOIN 获取关联名称
	dataQuery := s.db.Table("dishes").
		Select(`dishes.*, windows.name as window_name, windows.cafeteria_id,
			dish_categories.name as category_name`).
		Joins("LEFT JOIN windows ON windows.id = dishes.window_id").
		Joins("LEFT JOIN dish_categories ON dish_categories.id = dishes.category_id")
	dataQuery = s.buildDishFilter(dataQuery, q)

	var tmp []dishRow
	dataQuery.Order("dishes.id asc").Offset((q.Page - 1) * q.Size).Limit(q.Size).Scan(&tmp)

	rows := make([]types.DishVO, 0, len(tmp))
	for _, r := range tmp {
		rows = append(rows, types.DishVO{
			ID:            r.ID,
			WindowID:      r.WindowID,
			CategoryID:    r.CategoryID,
			Name:          r.Name,
			Price:         r.Price,
			OriginPrice:   r.OriginPrice,
			Status:        r.Status,
			Tags:          common.StringValue(r.Tags),
			CafeteriaName: model.CafeteriaNames[r.CafeteriaID],
			WindowName:    r.WindowName,
			CategoryName:  r.CategoryName,
		})
	}

	result := &types.PaginatedRows{Total: total, Rows: rows}
	cacheSetJSON(ctx, cacheKeyStr, result, cacheTTLDishes)
	return result, nil
}

func (s *CafeteriaService) CreateDish(d *model.Dish) error {
	return s.db.Create(d).Error
}

// BatchCreateDishes 批量导入菜品（同窗口）
func (s *CafeteriaService) BatchCreateDishes(req *types.BatchCreateDishRequest) (int, error) {
	dishes := make([]model.Dish, len(req.Dishes))
	for i, item := range req.Dishes {
		dishes[i] = model.Dish{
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
	return len(dishes), nil
}

func (s *CafeteriaService) UpdateDish(id int, data map[string]any) error {
	return s.db.Model(&model.Dish{}).Where("id = ?", id).Updates(data).Error
}

func (s *CafeteriaService) DeleteDish(id int) error {
	return s.db.Delete(&model.Dish{}, id).Error
}

// ---------- 比价 ----------

// buildCompareFilter 构建比价 WHERE 条件
func (s *CafeteriaService) buildCompareFilter(tx *gorm.DB, q *types.CompareQuery) *gorm.DB {
	tx = tx.Where("dishes.status = 1")
	if q.CampusID > 0 {
		tx = tx.Where("windows.campus_id = ?", q.CampusID)
	}
	if q.CafeteriaID > 0 {
		tx = tx.Where("windows.cafeteria_id = ?", q.CafeteriaID)
	}
	if q.CategoryID > 0 {
		tx = tx.Where("dishes.category_id = ?", q.CategoryID)
	}
	if q.Keyword != "" {
		tx = tx.Where("dishes.name ILIKE ?", "%"+q.Keyword+"%")
	}
	return tx
}

func (s *CafeteriaService) Compare(q *types.CompareQuery) (*types.CompareResponse, error) {
	ctx := context.Background()
	cacheKeyStr := common.CacheKeyCafeteriaCompare(cacheKey("compare", q))
	var cached types.CompareResponse
	if cacheGetJSON(ctx, cacheKeyStr, &cached) {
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
		Select(`dishes.*, windows.name as window_name, windows.cafeteria_id,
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
		rows[i] = types.DishVO{
			ID:            r.ID,
			WindowID:      r.WindowID,
			CategoryID:    r.CategoryID,
			Name:          r.Name,
			Price:         r.Price,
			OriginPrice:   r.OriginPrice,
			Status:        r.Status,
			Tags:          common.StringValue(r.Tags),
			CafeteriaName: model.CafeteriaNames[r.CafeteriaID],
			WindowName:    r.WindowName,
			CategoryName:  r.CategoryName,
			IsLowest:      r.Price == stats.MinPrice,
		}
	}

	result := &types.CompareResponse{Items: rows, Total: sr.Count, Stats: stats}
	cacheSetJSON(ctx, cacheKeyStr, result, cacheTTLCompare)
	return result, nil
}
