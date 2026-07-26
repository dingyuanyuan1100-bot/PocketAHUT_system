package canteen

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/domye/campus/pkg/password"
	"github.com/domye/campus/storage/redis"
	goredis "github.com/go-redis/redis/v8"
)

// ---------- 缓存键前缀 ----------

// 公开缓存键前缀常量，供应用层缓存失效使用。
const (
	CacheKeyDishes     = "cache:canteen:dishes"
	CacheKeyWindows    = "cache:canteen:windows"
	CacheKeyCompare    = "cache:canteen:compare"
	CacheKeyCategories = "cache:canteen:categories"
)

const (
	dishesKeyPrefix  = CacheKeyDishes + ":%s"
	windowsKeyPrefix = CacheKeyWindows + ":%s"
	compareKeyPrefix = CacheKeyCompare + ":%s"
	categoriesKey    = CacheKeyCategories
)

// keyHash 将任意参数序列化为 MD5 字符串，用于生成缓存键后缀
func keyHash(prefix string, params any) string {
	b, _ := json.Marshal(params)
	return fmt.Sprintf("%s:%s", prefix, password.MD5Hash(string(b)))
}

// WindowsKey 生成窗口列表缓存键
func (r *CanteenCacheRepo) WindowsKey(params any) string { return keyHash("windows", params) }
func (r *CanteenCacheRepo) DishesKey(params any) string  { return keyHash("dishes", params) }
func (r *CanteenCacheRepo) CompareKey(params any) string { return keyHash("compare", params) }

// ---------- Repo ----------

type CanteenCacheRepo struct {
	rc *redis.Client
}

// NewCanteenCacheRepo 创建食堂缓存仓库
func NewCanteenCacheRepo(client *goredis.Client) *CanteenCacheRepo {
	return &CanteenCacheRepo{rc: redis.NewClient(client)}
}

// ---------- 菜品缓存 ----------

func (r *CanteenCacheRepo) SetDishes(ctx context.Context, paramsHash string, dishes any, ttl time.Duration) error {
	key := fmt.Sprintf(dishesKeyPrefix, paramsHash)
	return r.rc.SetJSON(ctx, key, dishes, ttl)
}

func (r *CanteenCacheRepo) GetDishes(ctx context.Context, paramsHash string, dest any) error {
	key := fmt.Sprintf(dishesKeyPrefix, paramsHash)
	return r.rc.GetJSON(ctx, key, dest)
}

// ---------- 窗口缓存 ----------

func (r *CanteenCacheRepo) SetWindows(ctx context.Context, paramsHash string, windows any, ttl time.Duration) error {
	key := fmt.Sprintf(windowsKeyPrefix, paramsHash)
	return r.rc.SetJSON(ctx, key, windows, ttl)
}

func (r *CanteenCacheRepo) GetWindows(ctx context.Context, paramsHash string, dest any) error {
	key := fmt.Sprintf(windowsKeyPrefix, paramsHash)
	return r.rc.GetJSON(ctx, key, dest)
}

// ---------- 比价缓存 ----------

func (r *CanteenCacheRepo) SetCompare(ctx context.Context, paramsHash string, data any, ttl time.Duration) error {
	key := fmt.Sprintf(compareKeyPrefix, paramsHash)
	return r.rc.SetJSON(ctx, key, data, ttl)
}

func (r *CanteenCacheRepo) GetCompare(ctx context.Context, paramsHash string, dest any) error {
	key := fmt.Sprintf(compareKeyPrefix, paramsHash)
	return r.rc.GetJSON(ctx, key, dest)
}

// ---------- 分类缓存 ----------

func (r *CanteenCacheRepo) SetCategories(ctx context.Context, categories any, ttl time.Duration) error {
	return r.rc.SetJSON(ctx, categoriesKey, categories, ttl)
}

func (r *CanteenCacheRepo) GetCategories(ctx context.Context, dest any) error {
	return r.rc.GetJSON(ctx, categoriesKey, dest)
}

// ---------- 缓存失效 ----------

func (r *CanteenCacheRepo) InvalidateByPrefix(ctx context.Context, prefix string) error {
	return r.rc.DelByPrefix(ctx, prefix)
}
