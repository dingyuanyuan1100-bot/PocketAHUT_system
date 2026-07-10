package service

import (
	"context"
	"time"

	"github.com/domye/campus/common"
	canteenDB "github.com/domye/campus/storage/database/canteen"
	storageRedis "github.com/domye/campus/storage/redis"
	canteenCache "github.com/domye/campus/storage/redis/canteen"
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

type CanteenService struct{}

func NewCanteenService() *CanteenService {
	return &CanteenService{}
}

// invalidateCache 清除指定的 Redis 缓存前缀
func (s *CanteenService) invalidateCache(prefixes ...string) {
	ctx := context.Background()
	for _, p := range prefixes {
		_ = canteenCache.InvalidateByPrefix(ctx, p)
	}
}

// ---------- 窗口 CRUD ----------

func (s *CanteenService) ListWindows(q *types.WindowQuery) (*types.PaginatedRows, error) {
	ctx := context.Background()
	paramsHash := storageRedis.CacheKey("windows", q)
	var cached types.PaginatedRows
	if err := canteenCache.GetWindows(ctx, paramsHash, &cached); err == nil {
		return &cached, nil
	}

	total, list, err := canteenDB.ListWindows(ctx, q.CampusID, q.CanteenID, q.Keyword, q.Page, q.Size)
	if err != nil {
		return nil, err
	}

	result := &types.PaginatedRows{Total: total, Rows: list}
	_ = canteenCache.SetWindows(ctx, paramsHash, result, cacheTTLWindows)
	return result, nil
}

func (s *CanteenService) CreateWindow(w *canteenDB.Window) error {
	if err := canteenDB.CreateWindow(context.Background(), w); err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:windows")
	return nil
}

func (s *CanteenService) UpdateWindow(id int, data map[string]any) error {
	if err := canteenDB.UpdateWindow(context.Background(), id, data); err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:windows")
	return nil
}

func (s *CanteenService) DeleteWindow(id int) error {
	if err := canteenDB.DeleteWindow(context.Background(), id); err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:windows")
	return nil
}

// ---------- 分类 CRUD ----------

func (s *CanteenService) ListCategories() ([]canteenDB.DishCategory, error) {
	ctx := context.Background()
	var cached []canteenDB.DishCategory
	if err := canteenCache.GetCategories(ctx, &cached); err == nil {
		return cached, nil
	}

	list, err := canteenDB.ListCategories(ctx)
	if err != nil {
		return nil, err
	}
	_ = canteenCache.SetCategories(ctx, list, cacheTTLCategories)
	return list, nil
}

func (s *CanteenService) CreateCategory(c *canteenDB.DishCategory) error {
	if err := canteenDB.CreateCategory(context.Background(), c); err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:categories")
	return nil
}

func (s *CanteenService) UpdateCategory(id int, data map[string]any) error {
	if err := canteenDB.UpdateCategory(context.Background(), id, data); err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:categories")
	return nil
}

func (s *CanteenService) DeleteCategory(id int) error {
	if err := canteenDB.DeleteCategory(context.Background(), id); err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:categories")
	return nil
}

// ---------- 菜品 CRUD + 多条件查询 ----------

func (s *CanteenService) ListDishes(q *types.DishQuery) (*types.PaginatedRows, error) {
	ctx := context.Background()
	paramsHash := storageRedis.CacheKey("dishes", q)
	var cached types.PaginatedRows
	if err := canteenCache.GetDishes(ctx, paramsHash, &cached); err == nil {
		return &cached, nil
	}

	total, tmp, err := canteenDB.ListDishes(ctx, q.CampusID, q.CanteenID, q.WindowID, q.CategoryID,
		q.Keyword, q.PriceMin, q.PriceMax, q.Status, q.Page, q.Size)
	if err != nil {
		return nil, err
	}

	rows := make([]types.DishVO, 0, len(tmp))
	for _, r := range tmp {
		rows = append(rows, toDishVO(r, false))
	}

	result := &types.PaginatedRows{Total: total, Rows: rows}
	_ = canteenCache.SetDishes(ctx, paramsHash, result, cacheTTLDishes)
	return result, nil
}

func (s *CanteenService) CreateDish(d *canteenDB.Dish) error {
	if err := canteenDB.CreateDish(context.Background(), d); err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:dishes", "cache:canteen:compare")
	return nil
}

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
	if err := canteenDB.BatchCreateDishes(context.Background(), dishes); err != nil {
		return 0, err
	}
	s.invalidateCache("cache:canteen:dishes", "cache:canteen:compare")
	return len(dishes), nil
}

func (s *CanteenService) UpdateDish(id int, data map[string]any) error {
	if err := canteenDB.UpdateDish(context.Background(), id, data); err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:dishes", "cache:canteen:compare")
	return nil
}

func (s *CanteenService) DeleteDish(id int) error {
	if err := canteenDB.DeleteDish(context.Background(), id); err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:dishes", "cache:canteen:compare")
	return nil
}

// ---------- 比价 ----------

func (s *CanteenService) Compare(q *types.CompareQuery) (*types.CompareResponse, error) {
	ctx := context.Background()
	paramsHash := storageRedis.CacheKey("compare", q)
	var cached types.CompareResponse
	if err := canteenCache.GetCompare(ctx, paramsHash, &cached); err == nil {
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

	stats, err := canteenDB.GetCompareStats(ctx, q.CampusID, q.CanteenID, q.CategoryID, q.Keyword)
	if err != nil {
		return nil, err
	}

	tmp, err := canteenDB.CompareDishes(ctx, q.CampusID, q.CanteenID, q.CategoryID, q.Keyword, page, size, order)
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
	_ = canteenCache.SetCompare(ctx, paramsHash, result, cacheTTLCompare)
	return result, nil
}
