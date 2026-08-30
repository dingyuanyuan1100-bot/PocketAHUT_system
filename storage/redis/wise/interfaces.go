package wise

import (
	"context"
	"time"
)

// SessionCacheRepoInterface 88wise 会话缓存仓库接口
type SessionCacheRepoInterface interface {
	GetSession(ctx context.Context, tokenKey string) (map[string]string, error)
	SetSession(ctx context.Context, tokenKey string, cookies map[string]string, ttl time.Duration) error
	DelSession(ctx context.Context, tokenKey string) error
}
