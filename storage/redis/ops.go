package redis

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"time"

	goredis "github.com/go-redis/redis/v8"
)

// ---------- 通用操作 ----------

// Get 获取字符串值
func Get(ctx context.Context, key string) (string, error) {
	if !redisAvailable() {
		return "", fmt.Errorf("redis 未启用")
	}
	return RDB.Get(ctx, key).Result()
}

// Set 设置带过期时间的值
func Set(ctx context.Context, key string, value any, expiration time.Duration) error {
	if !redisAvailable() {
		return fmt.Errorf("redis 未启用")
	}
	return RDB.Set(ctx, key, value, expiration).Err()
}

// Del 删除键
func Del(ctx context.Context, keys ...string) error {
	if !redisAvailable() {
		return fmt.Errorf("redis 未启用")
	}
	return RDB.Del(ctx, keys...).Err()
}

// DelByPrefix 使用 Lua 脚本按前缀批量删除键
func DelByPrefix(ctx context.Context, prefix string) error {
	if !redisAvailable() {
		return nil
	}
	script := `
local keys = redis.call("KEYS", ARGV[1])
if #keys > 0 then
	return redis.call("DEL", unpack(keys))
end
return 0
`
	return RDB.Eval(ctx, script, nil, prefix+"*").Err()
}

// IsNil 判断错误是否为 redis 键不存在
func IsNil(err error) bool {
	return errors.Is(err, goredis.Nil)
}

// GetJSON 获取值并反序列化为 JSON 对象
func GetJSON(ctx context.Context, key string, dest any) error {
	data, err := Get(ctx, key)
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(data), dest)
}

// SetJSON 将对象序列化为 JSON 并存入 Redis
func SetJSON(ctx context.Context, key string, value any, expiration time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return Set(ctx, key, data, expiration)
}

// redisAvailable 统一检查 Redis 可用性
func redisAvailable() bool { return RedisEnabled && RDB != nil }

// ---------- 缓存便捷封装（静默跳过） ----------

// CacheGetJSON 从 Redis 获取并反序列化；Redis 未启用或出错返回 false
func CacheGetJSON(ctx context.Context, key string, dest any) bool {
	if !redisAvailable() {
		return false
	}
	if err := GetJSON(ctx, key, dest); err != nil {
		return false
	}
	return true
}

// CacheSetJSON 将对象序列化为 JSON 并存入 Redis；Redis 未启用时静默跳过
func CacheSetJSON(ctx context.Context, key string, val any, ttl time.Duration) {
	if !redisAvailable() {
		return
	}
	_ = SetJSON(ctx, key, val, ttl)
}

// ---------- 缓存键生成 ----------

// CacheKey 将任意参数序列化为 MD5 字符串，用于生成缓存键后缀
func CacheKey(prefix string, params any) string {
	b, _ := json.Marshal(params)
	h := md5.Sum(b)
	return fmt.Sprintf("%s:%s", prefix, hex.EncodeToString(h[:]))
}

// CacheKeyJwxtDaily 单天课表缓存键
func CacheKeyJwxtDaily(userID, date string) string {
	return fmt.Sprintf("cache:jwxt:daily:%s:%s", userID, date)
}

// CacheKeyJwxtWeekly 周课表缓存键
func CacheKeyJwxtWeekly(userID, date string) string {
	return fmt.Sprintf("cache:jwxt:weekly:%s:%s", userID, date)
}

// CacheKeyJwxtExam 考试安排缓存键
func CacheKeyJwxtExam(userID, semester string) string {
	return fmt.Sprintf("cache:jwxt:exam:%s:%s", userID, semester)
}

// CacheKeyJwxtTrainingPlan 培养方案缓存键
func CacheKeyJwxtTrainingPlan(userID string) string {
	return fmt.Sprintf("cache:jwxt:training:%s", userID)
}

// CacheKeyJwxtTextbook 教材查询缓存键
func CacheKeyJwxtTextbook(userID, semester string) string {
	return fmt.Sprintf("cache:jwxt:textbook:%s:%s", userID, semester)
}

// CacheKeyJwxtRankingProof 成绩排名证明缓存键
func CacheKeyJwxtRankingProof(userID string) string {
	return fmt.Sprintf("cache:jwxt:ranking:%s", userID)
}

// ---------- 食堂缓存键 ----------

func CacheKeyCanteenDishes(params string) string {
	return fmt.Sprintf("cache:canteen:dishes:%s", params)
}

func CacheKeyCanteenCompare(params string) string {
	return fmt.Sprintf("cache:canteen:compare:%s", params)
}

func CacheKeyCanteenWindows(params string) string {
	return fmt.Sprintf("cache:canteen:windows:%s", params)
}

func CacheKeyCanteenCategories() string {
	return "cache:canteen:categories"
}

func CacheKeyNotificationLatest() string {
	return "cache:notification:latest"
}

// ---------- 新闻缓存键 ----------

func CacheKeyNewsList(newsType string) string {
	return fmt.Sprintf("cache:news:list:%s", newsType)
}

func CacheKeyNewsArticle(urlHash string, viaVPN bool) string {
	suffix := "direct"
	if viaVPN {
		suffix = "vpn"
	}
	return fmt.Sprintf("cache:news:article:%s:%s", urlHash, suffix)
}

// ---------- 工具 ----------

// AddRandomTimeShift 在 [min, max] 范围内产生随机偏移，用于缓存 TTL 抖动防雪崩
func AddRandomTimeShift(min, max time.Duration) time.Duration {
	if min > max {
		min, max = max, min
	}
	rangeDur := max - min
	if rangeDur == 0 {
		return min
	}
	return min + time.Duration(rand.Int63n(int64(rangeDur)+1))
}
