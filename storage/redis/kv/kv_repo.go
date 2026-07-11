package kv

import (
	"context"
	"time"

	"github.com/domye/campus/storage/redis"
)

// Default 包级默认仓库（供 mail service 等非 DI 场景使用）
var Default = NewKvRepo()

// 包级函数（mail service 兼容）
func Set(ctx context.Context, key string, value any, expiration time.Duration) error {
	return Default.Set(ctx, key, value, expiration)
}

func Get(ctx context.Context, key string) (string, error) {
	return Default.Get(ctx, key)
}

func Del(ctx context.Context, keys ...string) error {
	return Default.Del(ctx, keys...)
}

func SetNX(ctx context.Context, key string, value any, expiration time.Duration) (bool, error) {
	return Default.SetNX(ctx, key, value, expiration)
}

func IsNil(err error) bool {
	return Default.IsNil(err)
}

// KvRepo 通用键值操作，适用于非领域特定的 Redis 存取场景
// （如分布式锁、验证码、限流器、调度器状态等）
type KvRepo struct{}

func NewKvRepo() *KvRepo {
	return &KvRepo{}
}

// Get 获取字符串值
func (r *KvRepo) Get(ctx context.Context, key string) (string, error) {
	return redis.Get(ctx, key)
}

// Set 设置带过期时间的值
func (r *KvRepo) Set(ctx context.Context, key string, value any, expiration time.Duration) error {
	return redis.Set(ctx, key, value, expiration)
}

// Del 删除键
func (r *KvRepo) Del(ctx context.Context, keys ...string) error {
	return redis.Del(ctx, keys...)
}

// SetNX 原子地设置键值（仅键不存在时），返回是否设置成功
func (r *KvRepo) SetNX(ctx context.Context, key string, value any, expiration time.Duration) (bool, error) {
	return redis.SetNX(ctx, key, value, expiration)
}

// IsNil 判断错误是否为 redis 键不存在
func (r *KvRepo) IsNil(err error) bool {
	return redis.IsNil(err)
}
