package schedule

import "context"

// CacheRepoInterface 调度模块缓存仓库接口
type CacheRepoInterface interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key, value string, ttl int64) error
	IsNil(err error) bool
}
