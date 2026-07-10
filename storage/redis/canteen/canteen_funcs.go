package canteen

import (
	"context"
	"time"
)

// ---------- 缓存键生成（委托到 Default） ----------

func WindowsKey(params any) string { return Default.WindowsKey(params) }
func DishesKey(params any) string  { return Default.DishesKey(params) }
func CompareKey(params any) string { return Default.CompareKey(params) }

// ---------- 菜品缓存（委托到 Default） ----------

func SetDishes(ctx context.Context, paramsHash string, dishes any, ttl time.Duration) error {
	return Default.SetDishes(ctx, paramsHash, dishes, ttl)
}

func GetDishes(ctx context.Context, paramsHash string, dest any) error {
	return Default.GetDishes(ctx, paramsHash, dest)
}

// ---------- 窗口缓存（委托到 Default） ----------

func SetWindows(ctx context.Context, paramsHash string, windows any, ttl time.Duration) error {
	return Default.SetWindows(ctx, paramsHash, windows, ttl)
}

func GetWindows(ctx context.Context, paramsHash string, dest any) error {
	return Default.GetWindows(ctx, paramsHash, dest)
}

// ---------- 比价缓存（委托到 Default） ----------

func SetCompare(ctx context.Context, paramsHash string, data any, ttl time.Duration) error {
	return Default.SetCompare(ctx, paramsHash, data, ttl)
}

func GetCompare(ctx context.Context, paramsHash string, dest any) error {
	return Default.GetCompare(ctx, paramsHash, dest)
}

// ---------- 分类缓存（委托到 Default） ----------

func SetCategories(ctx context.Context, categories any, ttl time.Duration) error {
	return Default.SetCategories(ctx, categories, ttl)
}

func GetCategories(ctx context.Context, dest any) error {
	return Default.GetCategories(ctx, dest)
}

// ---------- 缓存失效（委托到 Default） ----------

func InvalidateByPrefix(ctx context.Context, prefix string) error {
	return Default.InvalidateByPrefix(ctx, prefix)
}
