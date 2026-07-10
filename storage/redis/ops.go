package redis

import (
	"context"
	"encoding/json"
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


