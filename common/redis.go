package common

import (
	"context"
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
