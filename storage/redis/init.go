package redis

import (
	"fmt"
	"os"

	"github.com/go-redis/redis/v8"
)

// InitRedis 初始化 Redis 连接，返回客户端实例
func InitRedis(connString string, poolSize int, debug bool) (*redis.Client, error) {
	client, err := connectRedis(connString, poolSize, debug)
	if err != nil {
		return nil, err
	}

	if debug {
		fmt.Fprintf(os.Stdout, "[SYS] Redis 各领域缓存层已初始化\n")
	}
	return client, nil
}

// CloseRedis 释放 Redis 连接
func CloseRedis(client *redis.Client) {
	if client != nil {
		_ = client.Close()
	}
}
