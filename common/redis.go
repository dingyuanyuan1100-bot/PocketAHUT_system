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
	SysLog("Redis 连接字符串已设置，尝试连接...")
	opt, err := redis.ParseURL(os.Getenv("REDIS_CONN_STRING"))
	if err != nil {
		SysError("无法解析 Redis 连接字符串: " + err.Error() + "，Redis 功能将禁用")
		RedisEnabled = false
		return nil
	}
	opt.PoolSize = GetEnvOrDefault("REDIS_POOL_SIZE", 10)
	RDB = redis.NewClient(opt)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = RDB.Ping(ctx).Result()
	if err != nil {
		SysError("Redis ping 测试失败: " + err.Error() + "，Redis 功能将禁用")
		RedisEnabled = false
		return nil
	}

	if DebugEnabled {
		SysLog(fmt.Sprintf("Redis已连接到 %s", opt.Addr))
		SysLog(fmt.Sprintf("Redis 数据库: %d", opt.DB))
	}
	return nil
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

// RedisExists 检查键是否存在
func RedisExists(key string) (bool, error) {
	if !RedisEnabled {
		return false, fmt.Errorf("redis 未启用")
	}
	n, err := RDB.Exists(context.Background(), key).Result()
	return n > 0, err
}

// ---------- 缓存键生成 ----------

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

// ExpireAtTodayNoon 计算到当天 12:00 的剩余时间
// 如果当前时间已过 12:00，返回 0（不过期，由调用方判断是否使用缓存）
func ExpireAtTodayNoon() time.Duration {
	now := time.Now()
	noon := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, now.Location())
	if now.After(noon) {
		return 0
	}
	return noon.Sub(now)
}
