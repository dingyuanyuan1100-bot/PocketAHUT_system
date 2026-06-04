package common

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/go-redis/redis/v8"
)

var RDB *redis.Client
var RedisEnabled = true

func RedisKeyCacheSeconds() int {
	return SyncFrequency
}

// 初始化Redis客户端 该函数在init()之后被调用
func InitRedisClient() (err error) {
	if os.Getenv("REDIS_CONN_STRING") == "" {
		RedisEnabled = false
		SysLog("REDIS_CONN_STRING 未设置，Redis 未启用")
		return nil
	}
	if os.Getenv("SYNC_FREQUENCY") == "" {
		SysLog("SYNC_FREQUENCY 未设置，使用默认值 60")
		SyncFrequency = 60
	}
	SysLog("Redis已启用")
	opt, err := redis.ParseURL(os.Getenv("REDIS_CONN_STRING"))
	if err != nil {
		FatalLog("无法解析 Redis 连接字符串： " + err.Error())
	}
	opt.PoolSize = GetEnvOrDefault("REDIS_POOL_SIZE", 10)
	RDB = redis.NewClient(opt)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = RDB.Ping(ctx).Result()
	if err != nil {
		FatalLog("Redis ping 测试失败：" + err.Error())
	}
	if DebugEnabled {
		SysLog(fmt.Sprintf("Redis已连接到 %s", opt.Addr))
		SysLog(fmt.Sprintf("Redis 数据库: %d", opt.DB))
	}
	return err
}

// ---------- 通用 Redis 操作封装 ----------

// RedisGet 获取字符串值
func RedisGet(key string) (string, error) {
	if !RedisEnabled {
		return "", fmt.Errorf("redis 未启用")
	}
	return RDB.Get(context.Background(), key).Result()
}

// RedisSet 设置带过期时间的值
func RedisSet(key string, value interface{}, expiration time.Duration) error {
	if !RedisEnabled {
		return fmt.Errorf("redis 未启用")
	}
	return RDB.Set(context.Background(), key, value, expiration).Err()
}

// RedisDel 删除键
func RedisDel(key string) error {
	if !RedisEnabled {
		return fmt.Errorf("redis 未启用")
	}
	return RDB.Del(context.Background(), key).Err()
}

// RedisGetJSON 获取值并反序列化为 JSON 对象
func RedisGetJSON(key string, dest interface{}) error {
	data, err := RedisGet(key)
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(data), dest)
}

// RedisSetJSON 将对象序列化为 JSON 并存入 Redis
func RedisSetJSON(key string, value interface{}, expiration time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return RedisSet(key, data, expiration)
}
