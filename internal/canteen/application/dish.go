package application

import (
	"context"
	"errors"
	"time"

	"github.com/domye/campus/internal/canteen/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/pkg/strutil"
	canteenDB "github.com/domye/campus/storage/database/canteen"
	canteenCache "github.com/domye/campus/storage/redis/canteen"
	"gorm.io/gorm"
)

// ---------- 菜品 ----------

func (s *Service) ListDishes(ctx context.Context, q *DishQuery) (*httputil.PaginatedRows, error) {
	paramsHash := s.cacheRepo.ParamsHash(q)
	var cached httputil.PaginatedRows
	if err := s.cacheRepo.GetDishes(ctx, paramsHash, &cached); err == nil {
		return &cached, nil
	}

	total, tmp, err := s.dbRepo.ListDishes(ctx, canteenDB.DishFilter{
		CampusID: q.CampusID, CanteenID: q.CanteenID, WindowID: q.WindowID,
		CategoryID: q.CategoryID, Keyword: q.Keyword, PriceMin: q.PriceMin,
		PriceMax: q.PriceMax, Status: q.Status, Page: q.Page, Size: q.Size,
	})
	if err != nil {
		return nil, err
	}

	rows := make([]domain.DishVO, 0, len(tmp))
	for _, r := range tmp {
		rows = append(rows, toDishVO(r, false))
	}
	result := &httputil.PaginatedRows{Total: total, Rows: rows}
	if err := s.cacheRepo.SetDishes(ctx, paramsHash, result, time.Duration(s.ttlConfig.Dishes)*time.Second); err != nil {
		logger.SysError("写入菜品列表缓存失败: " + err.Error())
	}
	return result, nil
}

func (s *Service) windowExists(ctx context.Context, id int) (bool, error) {
	_, err := s.dbRepo.GetWindowByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (s *Service) CreateDish(ctx context.Context, req *CreateDishRequest) (*canteenDB.Dish, error) {
	ok, err := s.windowExists(ctx, req.WindowID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, apperror.NewAppError(apperror.ErrCodeNotFound, "窗口不存在")
	}
	dish := &canteenDB.Dish{
		WindowID:    req.WindowID,
		CategoryID:  req.CategoryID,
		Name:        req.Name,
		Price:       req.Price,
		OriginPrice: req.OriginPrice,
		Status:      req.Status,
		Tags:        strutil.StringPtr(req.Tags),
	}
	if err := s.dbRepo.CreateDish(ctx, dish); err != nil {
		return nil, err
	}
	s.invalidateCache(ctx, canteenCache.CacheKeyDishes, canteenCache.CacheKeyCompare)
	return dish, nil
}

func (s *Service) BatchCreateDishes(ctx context.Context, req *BatchCreateDishRequest) (int, error) {
	ok, err := s.windowExists(ctx, req.WindowID)
	if err != nil {
		return 0, err
	}
	if !ok {
		return 0, apperror.NewAppError(apperror.ErrCodeNotFound, "窗口不存在")
	}
	dishes := make([]canteenDB.Dish, len(req.Dishes))
	for i, item := range req.Dishes {
		dishes[i] = canteenDB.Dish{
			WindowID:    req.WindowID,
			CategoryID:  item.CategoryID,
			Name:        item.Name,
			Price:       item.Price,
			OriginPrice: item.OriginPrice,
			Tags:        strutil.StringPtr(item.Tags),
			Status:      1,
		}
	}
	if err := s.dbRepo.BatchCreateDishes(ctx, dishes); err != nil {
		return 0, err
	}
	s.invalidateCache(ctx, canteenCache.CacheKeyDishes, canteenCache.CacheKeyCompare)
	return len(dishes), nil
}

func (s *Service) UpdateDish(ctx context.Context, id int, data map[string]any) error {
	if err := s.dbRepo.UpdateDish(ctx, id, data); err != nil {
		return err
	}
	s.invalidateCache(ctx, canteenCache.CacheKeyDishes, canteenCache.CacheKeyCompare)
	return nil
}

func (s *Service) DeleteDish(ctx context.Context, id int) error {
	if err := s.dbRepo.DeleteDish(ctx, id); err != nil {
		return err
	}
	s.invalidateCache(ctx, canteenCache.CacheKeyDishes, canteenCache.CacheKeyCompare)
	return nil
}

// ---------- 比价 ----------

func (s *Service) Compare(ctx context.Context, q *CompareQuery) (*domain.CompareResponse, error) {
	paramsHash := s.cacheRepo.ParamsHash(q)
	var cached domain.CompareResponse
	if err := s.cacheRepo.GetCompare(ctx, paramsHash, &cached); err == nil {
		return &cached, nil
	}

	order := "dishes.price asc"
	if q.Sort == "desc" {
		order = "dishes.price desc"
	}

	tmp, err := s.dbRepo.CompareDishes(ctx, q.CampusID, q.CanteenID, q.CategoryID, q.Keyword, q.Page, q.Size, order)
	if err != nil {
		return nil, err
	}

	var total int64
	var minPrice, maxPrice float64
	if len(tmp) > 0 {
		total = tmp[0].TotalCount
		minPrice = tmp[0].MinPrice
		maxPrice = tmp[0].MaxPrice
	}

	dishStats := domain.CompareStats{Count: int(total), MinPrice: minPrice, MaxPrice: maxPrice}
	rows := make([]domain.DishVO, len(tmp))
	for i, r := range tmp {
		rows[i] = toDishVO(r.DishRow, r.Price == minPrice)
	}

	result := &domain.CompareResponse{Items: rows, Total: total, Stats: dishStats}
	if err := s.cacheRepo.SetCompare(ctx, paramsHash, result, time.Duration(s.ttlConfig.Compare)*time.Second); err != nil {
		logger.SysError("写入菜品对比缓存失败: " + err.Error())
	}
	return result, nil
}
