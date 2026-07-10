package redis

import (
	"fmt"
	"os"

	"github.com/domye/campus/config"
)

// InitRedis 初始化 Redis 连接
func InitRedis() error {
	client, err := connectRedis(config.RedisConnString(), config.RedisPoolSize())
	if err != nil {
		return err
	}

	RDB = client

	fmt.Fprintf(os.Stdout, "[SYS] Redis 各领域缓存层已初始化\n")
	return nil
}

// CloseRedis 释放 Redis 连接
func CloseRedis() {
	if RDB != nil {
		_ = RDB.Close()
		RDB = nil
	}
}
