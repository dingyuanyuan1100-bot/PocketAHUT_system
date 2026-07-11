package canteen

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/domye/campus/storage/redis"
)

// ---------- 缓存键前缀 ----------

const (
	dishesKeyPrefix  = "cache:canteen:dishes:%s"  // 菜品列表缓存
	windowsKeyPrefix = "cache:canteen:windows:%s" // 窗口列表缓存
	compareKeyPrefix = "cache:canteen:compare:%s" // 比价结果缓存
	categoriesKey    = "cache:canteen:categories" // 分类列表缓存
)

// keyHash 将任意参数序列化为 MD5 字符串，用于生成缓存键后缀
func keyHash(prefix string, params any) string {
	b, _ := json.Marshal(params)
	h := md5.Sum(b)
	return fmt.Sprintf("%s:%s", prefix, hex.EncodeToString(h[:]))
}

// WindowsKey 生成窗口列表缓存键
func (r *CanteenCacheRepo) WindowsKey(params any) string { return keyHash("windows", params) }

// DishesKey 生成菜品列表缓存键
func (r *CanteenCacheRepo) DishesKey(params any) string { return keyHash("dishes", params) }

// CompareKey 生成比价结果缓存键
func (r *CanteenCacheRepo) CompareKey(params any) string { return keyHash("compare", params) }

// ---------- Repo ----------

type CanteenCacheRepo struct{}

func NewCanteenCacheRepo() *CanteenCacheRepo {
	return &CanteenCacheRepo{}
}

// ---------- 菜品缓存 ----------

// SetDishes 缓存菜品列表
func (r *CanteenCacheRepo) SetDishes(ctx context.Context, paramsHash string, dishes any, ttl time.Duration) error {
	key := fmt.Sprintf(dishesKeyPrefix, paramsHash)
	return redis.SetJSON(ctx, key, dishes, ttl)
}

// GetDishes 获取菜品列表缓存
func (r *CanteenCacheRepo) GetDishes(ctx context.Context, paramsHash string, dest any) error {
	key := fmt.Sprintf(dishesKeyPrefix, paramsHash)
	return redis.GetJSON(ctx, key, dest)
}

// ---------- 窗口缓存 ----------

// SetWindows 缓存窗口列表
func (r *CanteenCacheRepo) SetWindows(ctx context.Context, paramsHash string, windows any, ttl time.Duration) error {
	key := fmt.Sprintf(windowsKeyPrefix, paramsHash)
	return redis.SetJSON(ctx, key, windows, ttl)
}

// GetWindows 获取窗口列表缓存
func (r *CanteenCacheRepo) GetWindows(ctx context.Context, paramsHash string, dest any) error {
	key := fmt.Sprintf(windowsKeyPrefix, paramsHash)
	return redis.GetJSON(ctx, key, dest)
}

// ---------- 比价缓存 ----------

// SetCompare 缓存比价结果
func (r *CanteenCacheRepo) SetCompare(ctx context.Context, paramsHash string, data any, ttl time.Duration) error {
	key := fmt.Sprintf(compareKeyPrefix, paramsHash)
	return redis.SetJSON(ctx, key, data, ttl)
}

// GetCompare 获取比价结果缓存
func (r *CanteenCacheRepo) GetCompare(ctx context.Context, paramsHash string, dest any) error {
	key := fmt.Sprintf(compareKeyPrefix, paramsHash)
	return redis.GetJSON(ctx, key, dest)
}

// ---------- 分类缓存 ----------

// SetCategories 缓存分类列表
func (r *CanteenCacheRepo) SetCategories(ctx context.Context, categories any, ttl time.Duration) error {
	return redis.SetJSON(ctx, categoriesKey, categories, ttl)
}

// GetCategories 获取分类列表缓存
func (r *CanteenCacheRepo) GetCategories(ctx context.Context, dest any) error {
	return redis.GetJSON(ctx, categoriesKey, dest)
}

// ---------- 缓存失效 ----------

// InvalidateByPrefix 按前缀批量清除缓存
// prefix 示例: "cache:canteen:dishes"
func (r *CanteenCacheRepo) InvalidateByPrefix(ctx context.Context, prefix string) error {
	return redis.DelByPrefix(ctx, prefix)
}
