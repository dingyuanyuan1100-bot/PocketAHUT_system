package redis

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/go-redis/redis/v8"
)

// maxIdleConnsFloor MinIdleConns 的上限，避免小实例上白占连接。
const maxIdleConnsFloor = 10

// connectRedis 根据配置创建 Redis 客户端
func connectRedis(connString string, poolSize int, debug bool) (*redis.Client, error) {
	if connString == "" {
		return nil, fmt.Errorf("Redis 连接字符串未设置")
	}

	opt, err := redis.ParseURL(connString)
	if err != nil {
		return nil, fmt.Errorf("解析 Redis 连接字符串失败: %w", err)
	}

	opt.PoolSize = poolSize
	// MinIdleConns 保持少量常驻空闲连接（最小池的一半，上限 10）：
	// 空闲期连接被上游回收后，首个请求无需同步重建连接。
	opt.MinIdleConns = min(poolSize/2, maxIdleConnsFloor)
	client := redis.NewClient(opt)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("Redis Ping 失败: %w", err)
	}

	if debug {
		fmt.Fprintf(os.Stdout, "[SYS] Redis 已连接到 %s (数据库 %d)\n", opt.Addr, opt.DB)
	}

	return client, nil
}
