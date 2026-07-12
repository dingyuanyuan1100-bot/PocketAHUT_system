package notification

import (
	"context"
	"time"
)

// CacheRepoInterface 通知公告缓存仓库接口。
type CacheRepoInterface interface {
	SetLatest(ctx context.Context, notification any, ttl time.Duration) error
	GetLatest(ctx context.Context, dest any) error
	DelLatest(ctx context.Context) error
}
