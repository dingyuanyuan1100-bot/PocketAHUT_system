package kv

import (
	"context"
	"time"

	"github.com/domye/campus/storage/redis"
	goredis "github.com/go-redis/redis/v8"
)

// KvRepo 通用键值操作
type KvRepo struct {
	rc *redis.Client
}

// NewKvRepo 创建通用键值仓库
func NewKvRepo(client *goredis.Client) *KvRepo {
	return &KvRepo{rc: redis.NewClient(client)}
}

func (r *KvRepo) Get(ctx context.Context, key string) (string, error) {
	return r.rc.Get(ctx, key)
}

func (r *KvRepo) Set(ctx context.Context, key string, value any, expiration time.Duration) error {
	return r.rc.Set(ctx, key, value, expiration)
}

func (r *KvRepo) Del(ctx context.Context, keys ...string) error {
	return r.rc.Del(ctx, keys...)
}

func (r *KvRepo) SetNX(ctx context.Context, key string, value any, expiration time.Duration) (bool, error) {
	return r.rc.SetNX(ctx, key, value, expiration)
}

func (r *KvRepo) IsNil(err error) bool {
	return r.rc.IsNil(err)
}
