package redis

import (
	"fmt"
	"os"

	"github.com/domye/campus/config"
	goredis "github.com/go-redis/redis/v8"

	canteenRedis "github.com/domye/campus/storage/redis/canteen"
	commentRedis "github.com/domye/campus/storage/redis/comment"
	notificationRedis "github.com/domye/campus/storage/redis/notification"
	syscredentialRedis "github.com/domye/campus/storage/redis/syscredential"
	userRedis "github.com/domye/campus/storage/redis/user"
)

// InitRedis 初始化 Redis 连接并初始化各领域子包默认实例
// 如果配置中未设置连接字符串，则 Redis 功能静默禁用
func InitRedis() error {
	client, err := connectRedis(config.RedisConnString(), config.RedisPoolSize())
	if err != nil {
		return err
	}
	if client == nil {
		return nil
	}

	RDB = client
	initRepos(client)

	fmt.Fprintf(os.Stdout, "[SYS] Redis 各领域缓存层已初始化\n")
	return nil
}

// initRepos 初始化各子包默认仓库实例
func initRepos(rdb *goredis.Client) {
	userRedis.SetRDB(rdb)
	canteenRedis.SetRDB(rdb)
	notificationRedis.SetRDB(rdb)
	commentRedis.SetRDB(rdb)
	syscredentialRedis.SetRDB(rdb)
}

// CloseRedis 释放 Redis 连接
func CloseRedis() {
	if RDB != nil {
		_ = RDB.Close()
		RDB = nil
		RedisEnabled = false
	}
}
