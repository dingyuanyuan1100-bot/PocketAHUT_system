package canteen

import (
	"context"
	"encoding/json"
	"time"

	"github.com/domye/campus/pkg/password"
	"github.com/domye/campus/storage/redis"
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

// paramsHash 将任意参数序列化为 MD5 字符串，用于生成缓存键后缀
func paramsHash(params any) string {
	b, _ := json.Marshal(params)
	return password.MD5Hash(string(b))
}

// WindowsKey 生成窗口列表缓存键后缀（纯 MD5，不含类型前缀）
func (r *CanteenCacheRepo) WindowsKey(params any) string { return paramsHash(params) }
func (r *CanteenCacheRepo) DishesKey(params any) string  { return paramsHash(params) }
func (r *CanteenCacheRepo) CompareKey(params any) string { return paramsHash(params) }

// ---------- Repo ----------

type CanteenCacheRepo struct {
	rc *redis.Client
}

// NewCanteenCacheRepo 创建食堂缓存仓库
func NewCanteenCacheRepo(rc *redis.Client) *CanteenCacheRepo {
	return &CanteenCacheRepo{rc: rc}
}

// ---------- 菜品缓存 ----------

func (r *CanteenCacheRepo) SetDishes(ctx context.Context, paramsHash string, dishes any, ttl time.Duration) error {
	return r.rc.SetJSONf(ctx, dishes, ttl, dishesKeyPrefix, paramsHash)
}

func (r *CanteenCacheRepo) GetDishes(ctx context.Context, paramsHash string, dest any) error {
	return r.rc.GetJSONf(ctx, dest, dishesKeyPrefix, paramsHash)
}

// ---------- 窗口缓存 ----------

func (r *CanteenCacheRepo) SetWindows(ctx context.Context, paramsHash string, windows any, ttl time.Duration) error {
	return r.rc.SetJSONf(ctx, windows, ttl, windowsKeyPrefix, paramsHash)
}

func (r *CanteenCacheRepo) GetWindows(ctx context.Context, paramsHash string, dest any) error {
	return r.rc.GetJSONf(ctx, dest, windowsKeyPrefix, paramsHash)
}

// ---------- 比价缓存 ----------

func (r *CanteenCacheRepo) SetCompare(ctx context.Context, paramsHash string, data any, ttl time.Duration) error {
	return r.rc.SetJSONf(ctx, data, ttl, compareKeyPrefix, paramsHash)
}

func (r *CanteenCacheRepo) GetCompare(ctx context.Context, paramsHash string, dest any) error {
	return r.rc.GetJSONf(ctx, dest, compareKeyPrefix, paramsHash)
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
