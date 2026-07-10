package redis

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand"
	"time"
)

// ---------- 通用操作 ----------

// Get 获取字符串值
func Get(ctx context.Context, key string) (string, error) {
	return RDB.Get(ctx, key).Result()
}

// Set 设置带过期时间的值
func Set(ctx context.Context, key string, value any, expiration time.Duration) error {
	return RDB.Set(ctx, key, value, expiration).Err()
}

// Del 删除键
func Del(ctx context.Context, keys ...string) error {
	return RDB.Del(ctx, keys...).Err()
}

// DelByPrefix 使用 Lua 脚本按前缀批量删除键
func DelByPrefix(ctx context.Context, prefix string) error {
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
	return err != nil && err.Error() == "redis: nil"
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

// SetNX 原子地设置键值（仅键不存在时），返回是否设置成功
func SetNX(ctx context.Context, key string, value any, expiration time.Duration) (bool, error) {
	return RDB.SetNX(ctx, key, value, expiration).Result()
}

// ---------- 缓存便捷封装 ----------

// CacheGetJSON 从 Redis 获取并反序列化；出错返回 false
func CacheGetJSON(ctx context.Context, key string, dest any) bool {
	if err := GetJSON(ctx, key, dest); err != nil {
		return false
	}
	return true
}

// CacheSetJSON 将对象序列化为 JSON 并存入 Redis
func CacheSetJSON(ctx context.Context, key string, val any, ttl time.Duration) {
	_ = SetJSON(ctx, key, val, ttl)
}

// ---------- 缓存键生成 ----------

// CacheKey 将任意参数序列化为 MD5 字符串，用于生成缓存键后缀
func CacheKey(prefix string, params any) string {
	b, _ := json.Marshal(params)
	h := md5.Sum(b)
	return fmt.Sprintf("%s:%s", prefix, hex.EncodeToString(h[:]))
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
