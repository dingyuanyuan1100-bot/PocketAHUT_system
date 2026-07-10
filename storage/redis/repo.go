package redis

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/domye/campus/config"
	"github.com/go-redis/redis/v8"
)

// RDB 全局 Redis 客户端，初始化后由 InitRedis 设置
var RDB *redis.Client

// connectRedis 根据配置创建 Redis 客户端
func connectRedis(connString string, poolSize int) (*redis.Client, error) {
	if connString == "" {
		return nil, fmt.Errorf("Redis 连接字符串未设置")
	}

	opt, err := redis.ParseURL(connString)
	if err != nil {
		return nil, fmt.Errorf("解析 Redis 连接字符串失败: %w", err)
	}

	opt.PoolSize = poolSize
	client := redis.NewClient(opt)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("Redis Ping 失败: %w", err)
	}

	if config.DebugEnabled() {
		fmt.Fprintf(os.Stdout, "[SYS] Redis 已连接到 %s (数据库 %d)\n", opt.Addr, opt.DB)
	}

	return client, nil
}
