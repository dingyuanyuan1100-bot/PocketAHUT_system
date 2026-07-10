package canteen

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	goredis "github.com/go-redis/redis/v8"
)

// ---------- 缓存键前缀 ----------

const (
	dishesKeyPrefix    = "cache:canteen:dishes:%s"    // 菜品列表缓存
	windowsKeyPrefix   = "cache:canteen:windows:%s"   // 窗口列表缓存
	compareKeyPrefix   = "cache:canteen:compare:%s"   // 比价结果缓存
	categoriesKey      = "cache:canteen:categories"   // 分类列表缓存
)

// ---------- Repo ----------

type CanteenCacheRepo struct {
	rdb *goredis.Client
}

var Default CanteenCacheRepo

func SetRDB(rdb *goredis.Client) {
	Default = CanteenCacheRepo{rdb: rdb}
}

// ---------- 菜品缓存 ----------

// SetDishes 缓存菜品列表
func (r *CanteenCacheRepo) SetDishes(ctx context.Context, paramsHash string, dishes any, ttl time.Duration) error {
	data, err := json.Marshal(dishes)
	if err != nil {
		return fmt.Errorf("序列化菜品缓存失败: %w", err)
	}
	key := fmt.Sprintf(dishesKeyPrefix, paramsHash)
	return r.rdb.Set(ctx, key, data, ttl).Err()
}

// GetDishes 获取菜品列表缓存
func (r *CanteenCacheRepo) GetDishes(ctx context.Context, paramsHash string, dest any) error {
	key := fmt.Sprintf(dishesKeyPrefix, paramsHash)
	return r.getJSON(ctx, key, dest)
}

// ---------- 窗口缓存 ----------

// SetWindows 缓存窗口列表
func (r *CanteenCacheRepo) SetWindows(ctx context.Context, paramsHash string, windows any, ttl time.Duration) error {
	data, err := json.Marshal(windows)
	if err != nil {
		return fmt.Errorf("序列化窗口缓存失败: %w", err)
	}
	key := fmt.Sprintf(windowsKeyPrefix, paramsHash)
	return r.rdb.Set(ctx, key, data, ttl).Err()
}

// GetWindows 获取窗口列表缓存
func (r *CanteenCacheRepo) GetWindows(ctx context.Context, paramsHash string, dest any) error {
	key := fmt.Sprintf(windowsKeyPrefix, paramsHash)
	return r.getJSON(ctx, key, dest)
}

// ---------- 比价缓存 ----------

// SetCompare 缓存比价结果
func (r *CanteenCacheRepo) SetCompare(ctx context.Context, paramsHash string, data any, ttl time.Duration) error {
	payload, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("序列化比价缓存失败: %w", err)
	}
	key := fmt.Sprintf(compareKeyPrefix, paramsHash)
	return r.rdb.Set(ctx, key, payload, ttl).Err()
}

// GetCompare 获取比价结果缓存
func (r *CanteenCacheRepo) GetCompare(ctx context.Context, paramsHash string, dest any) error {
	key := fmt.Sprintf(compareKeyPrefix, paramsHash)
	return r.getJSON(ctx, key, dest)
}

// ---------- 分类缓存 ----------

// SetCategories 缓存分类列表
func (r *CanteenCacheRepo) SetCategories(ctx context.Context, categories any, ttl time.Duration) error {
	data, err := json.Marshal(categories)
	if err != nil {
		return fmt.Errorf("序列化分类缓存失败: %w", err)
	}
	return r.rdb.Set(ctx, categoriesKey, data, ttl).Err()
}

// GetCategories 获取分类列表缓存
func (r *CanteenCacheRepo) GetCategories(ctx context.Context, dest any) error {
	return r.getJSON(ctx, categoriesKey, dest)
}

// ---------- 缓存失效 ----------

// InvalidateByPrefix 按前缀批量清除缓存
// prefix 示例: "cache:canteen:dishes"
func (r *CanteenCacheRepo) InvalidateByPrefix(ctx context.Context, prefix string) error {
	script := `
local keys = redis.call("KEYS", ARGV[1])
if #keys > 0 then
	return redis.call("DEL", unpack(keys))
end
return 0
`
	return r.rdb.Eval(ctx, script, nil, prefix+"*").Err()
}

// ---------- 内部 ----------

func (r *CanteenCacheRepo) getJSON(ctx context.Context, key string, dest any) error {
	data, err := r.rdb.Get(ctx, key).Bytes()
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}
