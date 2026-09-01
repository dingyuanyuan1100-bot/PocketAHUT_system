package schedule

import (
	"context"
	"time"

	"github.com/domye/campus/storage/redis"
)

// CacheRepo 调度模块缓存仓库
type CacheRepo struct {
	rc *redis.Client
}

// NewCacheRepo 创建调度模块缓存仓库
func NewCacheRepo(rc *redis.Client) *CacheRepo {
	return &CacheRepo{rc: rc}
}

func (r *CacheRepo) Get(ctx context.Context, key string) (string, error) {
	return r.rc.Get(ctx, key)
}

func (r *CacheRepo) Set(ctx context.Context, key, value string, ttl int64) error {
	return r.rc.Set(ctx, key, value, time.Duration(ttl)*time.Second)
}

func (r *CacheRepo) IsNil(err error) bool {
	return r.rc.IsNil(err)
}
