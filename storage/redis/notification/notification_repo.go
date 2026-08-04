package notification

import (
	"context"
	"time"

	"github.com/domye/campus/storage/redis"
)

const latestKey = "cache:notification:latest"

// NotificationCacheRepo 通知公告缓存仓库
type NotificationCacheRepo struct {
	rc *redis.Client
}

// NewNotificationCacheRepo 创建通知公告缓存仓库
func NewNotificationCacheRepo(client *redis.Client) *NotificationCacheRepo {
	return &NotificationCacheRepo{rc: client}
}

func (r *NotificationCacheRepo) SetLatest(ctx context.Context, notification any, ttl time.Duration) error {
	return r.rc.SetJSON(ctx, latestKey, notification, ttl)
}

func (r *NotificationCacheRepo) GetLatest(ctx context.Context, dest any) error {
	return r.rc.GetJSON(ctx, latestKey, dest)
}

func (r *NotificationCacheRepo) DelLatest(ctx context.Context) error {
	return r.rc.Del(ctx, latestKey)
}
