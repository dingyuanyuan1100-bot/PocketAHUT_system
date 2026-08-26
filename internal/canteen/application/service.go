package application

import (
	"context"
	"fmt"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/canteen/domain"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/pkg/strutil"
	canteenDB "github.com/domye/campus/storage/database/canteen"
	canteenCache "github.com/domye/campus/storage/redis/canteen"
)

func toDishVO(r canteenDB.DishRow, isLowest bool) domain.DishVO {
	return domain.DishVO{
		ID: r.ID, WindowID: r.WindowID, CategoryID: r.CategoryID,
		Name: r.Name, Price: r.Price, OriginPrice: r.OriginPrice,
		Status: r.Status, Tags: strutil.StringValue(r.Tags),
		CanteenName: canteenDB.CanteenNames[r.CanteenID], WindowName: r.WindowName,
		CategoryName: r.CategoryName, IsLowest: isLowest,
	}
}

// CacheTTLConfig 食堂缓存 TTL（单位：秒）
type CacheTTLConfig struct {
	Windows    int64
	Categories int64
	Dishes     int64
	Compare    int64
}

func TTLConfigFromApp(cfg config.CanteenConfig) CacheTTLConfig {
	return CacheTTLConfig{
		Windows:    int64(cfg.CacheTTLWindows),
		Categories: int64(cfg.CacheTTLCategories),
		Dishes:     int64(cfg.CacheTTLDishes),
		Compare:    int64(cfg.CacheTTLCompare),
	}
}

// Service 食堂服务
type Service struct {
	dbRepo    canteenDB.RepoInterface
	cacheRepo canteenCache.CacheRepoInterface
	ttlConfig CacheTTLConfig
}

// NewService 创建食堂服务
func NewService(dbRepo canteenDB.RepoInterface, cacheRepo canteenCache.CacheRepoInterface, ttlCfg CacheTTLConfig) *Service {
	return &Service{dbRepo: dbRepo, cacheRepo: cacheRepo, ttlConfig: ttlCfg}
}

func (s *Service) invalidateCache(ctx context.Context, prefixes ...string) {
	for _, p := range prefixes {
		if err := s.cacheRepo.InvalidateByPrefix(ctx, p); err != nil {
			logger.SysError(fmt.Sprintf("缓存失效失败 prefix=%s: %v", p, err))
		}
	}
}
