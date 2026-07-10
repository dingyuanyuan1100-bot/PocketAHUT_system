package redis

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/domye/campus/config"
	goredis "github.com/go-redis/redis/v8"
)

// RDB 全局 Redis 客户端，初始化后由 InitRedis 设置
var RDB *goredis.Client

// RedisEnabled 标记 Redis 是否可用
var RedisEnabled bool

// GetRDB 返回全局 Redis 客户端
func GetRDB() *goredis.Client {
	return RDB
}

// connectRedis 根据配置创建 Redis 客户端
// connString 为空时返回 nil 并标记为未启用
func connectRedis(connString string, poolSize int) (*goredis.Client, error) {
	if connString == "" {
		RedisEnabled = false
		fmt.Fprintf(os.Stderr, "[SYS] Redis 连接字符串未设置，Redis 未启用\n")
		return nil, nil
	}

	opt, err := goredis.ParseURL(connString)
	if err != nil {
		RedisEnabled = false
		return nil, fmt.Errorf("解析 Redis 连接字符串失败: %w", err)
	}

	opt.PoolSize = poolSize
	client := goredis.NewClient(opt)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		RedisEnabled = false
		_ = client.Close()
		return nil, fmt.Errorf("Redis Ping 失败: %w", err)
	}

	RedisEnabled = true

	if config.DebugEnabled() {
		fmt.Fprintf(os.Stdout, "[SYS] Redis 已连接到 %s (数据库 %d)\n", opt.Addr, opt.DB)
	}

	return client, nil
}
