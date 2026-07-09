package common

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/domye/campus/config"
	"github.com/go-redis/redis/v8"
)

var (
	RDB          *redis.Client
	RedisEnabled = true
)

// 初始化Redis客户端 该函数在init()之后被调用
// CloseRedis 释放 Redis 连接
func CloseRedis() {
	if RDB != nil {
		_ = RDB.Close()
	}
}

func InitRedisClient() (err error) {
	if config.RedisConnString() == "" {
		RedisEnabled = false
		SysLog("REDIS_CONN_STRING 未设置，Redis 未启用")
		return nil
	}
	SysLog("Redis 连接字符串已设置，尝试连接...")
	opt, err := redis.ParseURL(config.RedisConnString())
	if err != nil {
		SysError("无法解析 Redis 连接字符串: " + err.Error() + "，Redis 功能将禁用")
		RedisEnabled = false
		return nil
	}
	opt.PoolSize = config.RedisPoolSize()
	RDB = redis.NewClient(opt)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = RDB.Ping(ctx).Result()
	if err != nil {
		SysError("Redis ping 测试失败: " + err.Error() + "，Redis 功能将禁用")
		RedisEnabled = false
		return nil
	}

	if config.DebugEnabled() {
		SysLog(fmt.Sprintf("Redis已连接到 %s", opt.Addr))
		SysLog(fmt.Sprintf("Redis 数据库: %d", opt.DB))
	}
	return nil
}

// ---------- 通用 Redis 操作封装 ----------

// RedisGet 获取字符串值
// redisAvailable 统一检查 Redis 可用性
func redisAvailable() bool { return RedisEnabled && RDB != nil }

func RedisGet(ctx context.Context, key string) (string, error) {
	if !redisAvailable() {
		return "", fmt.Errorf("redis 未启用")
	}
	return RDB.Get(ctx, key).Result()
}

// RedisSet 设置带过期时间的值
func RedisSet(ctx context.Context, key string, value any, expiration time.Duration) error {
	if !redisAvailable() {
		return fmt.Errorf("redis 未启用")
	}
	return RDB.Set(ctx, key, value, expiration).Err()
}

// RedisDel 删除键
func RedisDel(ctx context.Context, key string) error {
	if !redisAvailable() {
		return fmt.Errorf("redis 未启用")
	}
	return RDB.Del(ctx, key).Err()
}

// RedisDelByPrefix 使用 Lua 脚本按前缀批量删除键
func RedisDelByPrefix(ctx context.Context, prefix string) error {
	if !RedisEnabled {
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

// RedisIsNil 判断错误是否为 redis 键不存在
func RedisIsNil(err error) bool {
	return errors.Is(err, redis.Nil)
}

// RedisGetJSON 获取值并反序列化为 JSON 对象
func RedisGetJSON(ctx context.Context, key string, dest any) error {
	data, err := RedisGet(ctx, key)
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(data), dest)
}

// RedisSetJSON 将对象序列化为 JSON 并存入 Redis
func RedisSetJSON(ctx context.Context, key string, value any, expiration time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return RedisSet(ctx, key, data, expiration)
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

// CacheKey 将任意参数序列化为 MD5 字符串，用于生成缓存键后缀
func CacheKey(prefix string, params any) string {
	b, _ := json.Marshal(params)
	h := md5.Sum(b)
	return fmt.Sprintf("%s:%s", prefix, hex.EncodeToString(h[:]))
}

// CacheGetJSON 从 Redis 获取并反序列化；Redis 未启用或出错返回 false
func CacheGetJSON(ctx context.Context, key string, dest any) bool {
	if !RedisEnabled {
		return false
	}
	if err := RedisGetJSON(ctx, key, dest); err != nil {
		return false
	}
	return true
}

// CacheSetJSON 将对象序列化为 JSON 并存入 Redis；Redis 未启用时静默跳过
func CacheSetJSON(ctx context.Context, key string, val any, ttl time.Duration) {
	if !RedisEnabled {
		return
	}
	_ = RedisSetJSON(ctx, key, val, ttl)
}

func AddRandomTimeShift(min time.Duration, max time.Duration) time.Duration {
	if min > max {
		min, max = max, min
	}

	rangeDur := max - min

	if rangeDur == 0 {
		return min
	}

	shift := min + time.Duration(rand.Int63n(int64(rangeDur)+1))
	return shift
}
