package canteen

import (
	"context"
	"time"
)

// CacheRepoInterface 食堂缓存仓库接口。
type CacheRepoInterface interface {
	WindowsKey(params any) string
	DishesKey(params any) string
	CompareKey(params any) string

	SetDishes(ctx context.Context, paramsHash string, dishes any, ttl time.Duration) error
	GetDishes(ctx context.Context, paramsHash string, dest any) error

	SetWindows(ctx context.Context, paramsHash string, windows any, ttl time.Duration) error
	GetWindows(ctx context.Context, paramsHash string, dest any) error

	SetCompare(ctx context.Context, paramsHash string, data any, ttl time.Duration) error
	GetCompare(ctx context.Context, paramsHash string, dest any) error

	SetCategories(ctx context.Context, categories any, ttl time.Duration) error
	GetCategories(ctx context.Context, dest any) error

	InvalidateByPrefix(ctx context.Context, prefix string) error
}
