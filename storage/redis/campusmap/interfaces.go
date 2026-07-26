package campusmap

import (
	"context"
	"time"
)

// CacheRepoInterface 校园地图缓存仓库接口。
type CacheRepoInterface interface {
	// Bootstrap 缓存
	SetBootstrap(ctx context.Context, data any, ttl time.Duration) error
	GetBootstrap(ctx context.Context, dest any) error

	// ListPlaces 分页缓存（按查询参数 hash）
	SetPlaces(ctx context.Context, paramsHash string, data any, ttl time.Duration) error
	GetPlaces(ctx context.Context, paramsHash string, dest any) error

	// GetPlace 单地点缓存（按地点 ID）
	SetPlace(ctx context.Context, id int, data any, ttl time.Duration) error
	GetPlace(ctx context.Context, id int, dest any) error

	// Trending 热门列表缓存（按校区）
	SetTrending(ctx context.Context, campusID int, data any, ttl time.Duration) error
	GetTrending(ctx context.Context, campusID int, dest any) error

	// InvalidateByPrefix 按前缀批量失效缓存
	InvalidateByPrefix(ctx context.Context, prefix string) error
}
