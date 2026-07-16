package application

import (
	"context"
	"time"

	"github.com/domye/campus/common"
	canteenDB "github.com/domye/campus/storage/database/canteen"
	canteenCache "github.com/domye/campus/storage/redis/canteen"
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


