package application

import (
	"context"
	"time"

	"github.com/domye/campus/common"
	canteenDB "github.com/domye/campus/storage/database/canteen"
	canteenCache "github.com/domye/campus/storage/redis/canteen"
	"github.com/domye/campus/pkg/apperror"
)

const (
	cacheTTLWindows    = 5 * time.Minute
	cacheTTLCategories = 5 * time.Minute
	cacheTTLDishes     = 2 * time.Minute
	cacheTTLCompare    = 2 * time.Minute
)

func toDishVO(r canteenDB.DishRow, isLowest bool) DishVO {
	return DishVO{
		ID: r.ID, WindowID: r.WindowID, CategoryID: r.CategoryID,
		Name: r.Name, Price: r.Price, OriginPrice: r.OriginPrice,
		Status: r.Status, Tags: common.StringValue(r.Tags),
		CanteenName: canteenDB.CanteenNames[r.CanteenID], WindowName: r.WindowName,
		CategoryName: r.CategoryName, IsLowest: isLowest,
	}
}

// Service 食堂服务
type Service struct {
	dbRepo    canteenDB.RepoInterface
	cacheRepo canteenCache.CacheRepoInterface
}

// NewService 创建食堂服务
func NewService(dbRepo canteenDB.RepoInterface, cacheRepo canteenCache.CacheRepoInterface) *Service {
	return &Service{dbRepo: dbRepo, cacheRepo: cacheRepo}
}

func (s *Service) invalidateCache(prefixes ...string) {
	ctx := context.Background()
	for _, p := range prefixes {
		_ = s.cacheRepo.InvalidateByPrefix(ctx, p)
	}
}

// ---------- 窗口 ----------

func (s *Service) ListWindows(q *WindowQuery) (*apperror.PaginatedRows, error) {
	ctx := context.Background()
	paramsHash := s.cacheRepo.WindowsKey(q)
	var cached apperror.PaginatedRows
	if err := s.cacheRepo.GetWindows(ctx, paramsHash, &cached); err == nil {
		return &cached, nil
	}

	total, list, err := s.dbRepo.ListWindows(ctx, q.CampusID, q.CanteenID, q.Keyword, q.Page, q.Size)
	if err != nil {
		return nil, err
	}
	result := &apperror.PaginatedRows{Total: total, Rows: list}
	_ = s.cacheRepo.SetWindows(ctx, paramsHash, result, cacheTTLWindows)
	return result, nil
}

func (s *Service) CreateWindow(w *canteenDB.Window) error {
	if err := s.dbRepo.CreateWindow(context.Background(), w); err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:windows")
	return nil
}

func (s *Service) UpdateWindow(id int, data map[string]any) error {
	if err := s.dbRepo.UpdateWindow(context.Background(), id, data); err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:windows")
	return nil
}

func (s *Service) DeleteWindow(id int) error {
	if err := s.dbRepo.DeleteWindow(context.Background(), id); err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:windows")
	return nil
}

// ---------- 分类 ----------

func (s *Service) ListCategories() ([]canteenDB.DishCategory, error) {
	ctx := context.Background()
	var cached []canteenDB.DishCategory
	if err := s.cacheRepo.GetCategories(ctx, &cached); err == nil {
		return cached, nil
	}

	list, err := s.dbRepo.ListCategories(ctx)
	if err != nil {
		return nil, err
	}
	_ = s.cacheRepo.SetCategories(ctx, list, cacheTTLCategories)
	return list, nil
}

func (s *Service) CreateCategory(c *canteenDB.DishCategory) error {
	if err := s.dbRepo.CreateCategory(context.Background(), c); err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:categories")
	return nil
}

func (s *Service) UpdateCategory(id int, data map[string]any) error {
	if err := s.dbRepo.UpdateCategory(context.Background(), id, data); err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:categories")
	return nil
}

func (s *Service) DeleteCategory(id int) error {
	if err := s.dbRepo.DeleteCategory(context.Background(), id); err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:categories")
	return nil
}

// ---------- 菜品 ----------

func (s *Service) ListDishes(q *DishQuery) (*apperror.PaginatedRows, error) {
	ctx := context.Background()
	paramsHash := s.cacheRepo.DishesKey(q)
	var cached apperror.PaginatedRows
	if err := s.cacheRepo.GetDishes(ctx, paramsHash, &cached); err == nil {
		return &cached, nil
	}

	total, tmp, err := s.dbRepo.ListDishes(ctx, q.CampusID, q.CanteenID, q.WindowID, q.CategoryID,
		q.Keyword, q.PriceMin, q.PriceMax, q.Status, q.Page, q.Size)
	if err != nil {
		return nil, err
	}

	rows := make([]DishVO, 0, len(tmp))
	for _, r := range tmp {
		rows = append(rows, toDishVO(r, false))
	}
	result := &apperror.PaginatedRows{Total: total, Rows: rows}
	_ = s.cacheRepo.SetDishes(ctx, paramsHash, result, cacheTTLDishes)
	return result, nil
}

func (s *Service) CreateDish(d *canteenDB.Dish) error {
	if err := s.dbRepo.CreateDish(context.Background(), d); err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:dishes", "cache:canteen:compare")
	return nil
}

func (s *Service) BatchCreateDishes(req *BatchCreateDishRequest) (int, error) {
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
	if err := s.dbRepo.BatchCreateDishes(context.Background(), dishes); err != nil {
		return 0, err
	}
	s.invalidateCache("cache:canteen:dishes", "cache:canteen:compare")
	return len(dishes), nil
}

func (s *Service) UpdateDish(id int, data map[string]any) error {
	if err := s.dbRepo.UpdateDish(context.Background(), id, data); err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:dishes", "cache:canteen:compare")
	return nil
}

func (s *Service) DeleteDish(id int) error {
	if err := s.dbRepo.DeleteDish(context.Background(), id); err != nil {
		return err
	}
	s.invalidateCache("cache:canteen:dishes", "cache:canteen:compare")
	return nil
}

// ---------- 比价 ----------

func (s *Service) Compare(q *CompareQuery) (*CompareResponse, error) {
	ctx := context.Background()
	paramsHash := s.cacheRepo.CompareKey(q)
	var cached CompareResponse
	if err := s.cacheRepo.GetCompare(ctx, paramsHash, &cached); err == nil {
		return &cached, nil
	}

	if q.Page < 1 {
		q.Page = 1
	}
	if q.Size < 1 {
		q.Size = 20
	}

	order := "dishes.price asc"
	if q.Sort == "desc" {
		order = "dishes.price desc"
	}

	stats, err := s.dbRepo.GetCompareStats(ctx, q.CampusID, q.CanteenID, q.CategoryID, q.Keyword)
	if err != nil {
		return nil, err
	}

	tmp, err := s.dbRepo.CompareDishes(ctx, q.CampusID, q.CanteenID, q.CategoryID, q.Keyword, q.Page, q.Size, order)
	if err != nil {
		return nil, err
	}

	dishStats := CompareStats{Count: int(stats.Count), MinPrice: stats.MinPrice, MaxPrice: stats.MaxPrice}
	rows := make([]DishVO, len(tmp))
	for i, r := range tmp {
		rows[i] = toDishVO(r, r.Price == stats.MinPrice)
	}

	result := &CompareResponse{Items: rows, Total: stats.Count, Stats: dishStats}
	_ = s.cacheRepo.SetCompare(ctx, paramsHash, result, cacheTTLCompare)
	return result, nil
}
