package wise

import (
	"context"
	"time"

	wiseDomain "github.com/domye/campus/internal/wise/domain"
)

// SessionCacheRepoInterface 88wise 会话缓存仓库接口
type SessionCacheRepoInterface interface {
	// GetSession 读取会话，未命中返回 (nil, nil)。
	GetSession(ctx context.Context, sessionKey string) (*wiseDomain.Session, error)
	// SetSession 缓存会话，ttl 与 88wise 会话 cookie 有效期对齐。
	SetSession(ctx context.Context, sessionKey string, session *wiseDomain.Session, ttl time.Duration) error
	DelSession(ctx context.Context, sessionKey string) error
	// GetPortal 读取缓存的 portal URL（会话过期后用于自动重登录），未命中返回空串。
	GetPortal(ctx context.Context, sessionKey string) (string, error)
	// SetPortal 持久化 portal URL，生命周期长于会话本身。
	SetPortal(ctx context.Context, sessionKey, portalURL string, ttl time.Duration) error
}
