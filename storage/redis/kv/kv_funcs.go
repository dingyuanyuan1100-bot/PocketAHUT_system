package kv

import (
	"context"
	"time"
)

// ---------- 通用键值操作（委托到 Default） ----------

func Get(ctx context.Context, key string) (string, error) {
	return Default.Get(ctx, key)
}

func Set(ctx context.Context, key string, value any, expiration time.Duration) error {
	return Default.Set(ctx, key, value, expiration)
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
