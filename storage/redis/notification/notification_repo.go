package notification

import (
	"context"
	"time"

	"github.com/domye/campus/storage/redis"
)

const latestKey = "cache:notification:latest"

// ---------- Repo ----------

type NotificationCacheRepo struct{}

func NewNotificationCacheRepo() *NotificationCacheRepo {
	return &NotificationCacheRepo{}
}

// SetLatest 缓存最新通知
func (r *NotificationCacheRepo) SetLatest(ctx context.Context, notification any, ttl time.Duration) error {
	return redis.SetJSON(ctx, latestKey, notification, ttl)
}

// GetLatest 获取最新通知缓存
func (r *NotificationCacheRepo) GetLatest(ctx context.Context, dest any) error {
	return redis.GetJSON(ctx, latestKey, dest)
}

// DelLatest 删除最新通知缓存
func (r *NotificationCacheRepo) DelLatest(ctx context.Context) error {
	return redis.Del(ctx, latestKey)
}
