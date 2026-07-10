package service

import (
	"context"
	"time"

	"github.com/domye/campus/common"
	canteenDB "github.com/domye/campus/storage/database/canteen"
	"github.com/domye/campus/types"
)

const (
	cacheTTLWindows    = 5 * time.Minute
	cacheTTLCategories = 5 * time.Minute
	cacheTTLDishes     = 2 * time.Minute
	cacheTTLCompare    = 2 * time.Minute
)

// toDishVO 将 DishRow 转换为 DishVO，isLowest 标记是否为当前页最低价
func toDishVO(r canteenDB.DishRow, isLowest bool) types.DishVO {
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
	repo *canteenDB.Repo
}

func NewCanteenService(repo *canteenDB.Repo) *CanteenService {
	return &CanteenService{repo: repo}
}

// invalidateCache 清除指定的 Redis 缓存前缀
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

	total, list, err := s.repo.ListWindows(ctx, q.CampusID, q.CanteenID, q.Keyword, q.Page, q.Size)
	if err != nil {
		return nil, err
	}

	result := &types.PaginatedRows{Total: total, Rows: list}
	common.CacheSetJSON(ctx, cacheKeyStr, result, cacheTTLWindows)
	return result, nil
}

func (s *CanteenService) CreateWindow(w *canteenDB.Window) error {
	if err := s.repo.CreateWindow(context.Background(), w); err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:windows")
	return nil
}

func (s *CanteenService) UpdateWindow(id int, data map[string]any) error {
	if err := s.repo.UpdateWindow(context.Background(), id, data); err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:windows")
	return nil
}

func (s *CanteenService) DeleteWindow(id int) error {
	if err := s.repo.DeleteWindow(context.Background(), id); err != nil {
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

	list, err := s.repo.ListCategories(ctx)
	if err != nil {
		return nil, err
	}
	common.CacheSetJSON(ctx, cacheKeyStr, list, cacheTTLCategories)
	return list, nil
}

func (s *CanteenService) CreateCategory(c *canteenDB.DishCategory) error {
	if err := s.repo.CreateCategory(context.Background(), c); err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:categories")
	return nil
}

func (s *CanteenService) UpdateCategory(id int, data map[string]any) error {
	if err := s.repo.UpdateCategory(context.Background(), id, data); err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:categories")
	return nil
}

func (s *CanteenService) DeleteCategory(id int) error {
	if err := s.repo.DeleteCategory(context.Background(), id); err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:categories")
	return nil
}

// ---------- 菜品 CRUD + 多条件查询 ----------

func (s *CanteenService) ListDishes(q *types.DishQuery) (*types.PaginatedRows, error) {
	ctx := context.Background()
	cacheKeyStr := common.CacheKeyCanteenDishes(common.CacheKey("dishes", q))
	var cached types.PaginatedRows
	if common.CacheGetJSON(ctx, cacheKeyStr, &cached) {
		return &cached, nil
	}

	total, tmp, err := s.repo.ListDishes(ctx, q.CampusID, q.CanteenID, q.WindowID, q.CategoryID,
		q.Keyword, q.PriceMin, q.PriceMax, q.Status, q.Page, q.Size)
	if err != nil {
		return nil, err
	}

	rows := make([]types.DishVO, 0, len(tmp))
	for _, r := range tmp {
		rows = append(rows, toDishVO(r, false))
	}

	result := &types.PaginatedRows{Total: total, Rows: rows}
	common.CacheSetJSON(ctx, cacheKeyStr, result, cacheTTLDishes)
	return result, nil
}

func (s *CanteenService) CreateDish(d *canteenDB.Dish) error {
	if err := s.repo.CreateDish(context.Background(), d); err != nil {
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
	if err := s.repo.BatchCreateDishes(context.Background(), dishes); err != nil {
		return 0, err
	}
	s.invalidateCache("cache:canteen:dishes", "cache:canteen:compare")
	return len(dishes), nil
}

func (s *CanteenService) UpdateDish(id int, data map[string]any) error {
	if err := s.repo.UpdateDish(context.Background(), id, data); err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:dishes", "cache:canteen:compare")
	return nil
}

func (s *CanteenService) DeleteDish(id int) error {
	if err := s.repo.DeleteDish(context.Background(), id); err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:dishes", "cache:canteen:compare")
	return nil
}

// ---------- 比价 ----------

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

	// 1. 聚合统计
	stats, err := s.repo.CompareStats(ctx, q.CampusID, q.CanteenID, q.CategoryID, q.Keyword)
	if err != nil {
		return nil, err
	}

	// 2. 分页数据
	tmp, err := s.repo.CompareDishes(ctx, q.CampusID, q.CanteenID, q.CategoryID, q.Keyword, page, size, order)
	if err != nil {
		return nil, err
	}

	dishStats := types.CompareStats{
		Count:    int(stats.Count),
		MinPrice: stats.MinPrice,
		MaxPrice: stats.MaxPrice,
	}

	rows := make([]types.DishVO, len(tmp))
	for i, r := range tmp {
		rows[i] = toDishVO(r, r.Price == stats.MinPrice)
	}

	result := &types.CompareResponse{Items: rows, Total: stats.Count, Stats: dishStats}
	common.CacheSetJSON(ctx, cacheKeyStr, result, cacheTTLCompare)
	return result, nil
}
