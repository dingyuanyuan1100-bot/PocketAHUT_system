package application

import (
	"context"

	"github.com/domye/campus/common"
	"github.com/domye/campus/pkg/apperror"
	canteenDB "github.com/domye/campus/storage/database/canteen"
)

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

func (s *Service) CreateDish(ctx context.Context, d *canteenDB.Dish) error {
	if err := s.dbRepo.CreateDish(context.Background(), d); err != nil {
		return err
	}
	s.invalidateCache(ctx, "cache:canteen:dishes", "cache:canteen:compare")
	return nil
}

func (s *Service) BatchCreateDishes(ctx context.Context, req *BatchCreateDishRequest) (int, error) {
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
	s.invalidateCache(ctx, "cache:canteen:dishes", "cache:canteen:compare")
	return len(dishes), nil
}

func (s *Service) UpdateDish(ctx context.Context, id int, data map[string]any) error {
	if err := s.dbRepo.UpdateDish(context.Background(), id, data); err != nil {
		return err
	}
	s.invalidateCache(ctx, "cache:canteen:dishes", "cache:canteen:compare")
	return nil
}

func (s *Service) DeleteDish(ctx context.Context, id int) error {
	if err := s.dbRepo.DeleteDish(context.Background(), id); err != nil {
		return err
	}
	s.invalidateCache(ctx, "cache:canteen:dishes", "cache:canteen:compare")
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
