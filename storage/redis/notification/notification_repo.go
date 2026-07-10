package notification

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	goredis "github.com/go-redis/redis/v8"
)

const latestKey = "cache:notification:latest"

// ---------- Repo ----------

type NotificationCacheRepo struct {
	rdb *goredis.Client
}

var Default NotificationCacheRepo

func SetRDB(rdb *goredis.Client) {
	Default = NotificationCacheRepo{rdb: rdb}
}

// SetLatest 缓存最新通知
func (r *NotificationCacheRepo) SetLatest(ctx context.Context, notification any, ttl time.Duration) error {
	data, err := json.Marshal(notification)
	if err != nil {
		return fmt.Errorf("序列化通知缓存失败: %w", err)
	}
	return r.rdb.Set(ctx, latestKey, data, ttl).Err()
}

// GetLatest 获取最新通知缓存
func (r *NotificationCacheRepo) GetLatest(ctx context.Context, dest any) error {
	data, err := r.rdb.Get(ctx, latestKey).Bytes()
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

// DelLatest 删除最新通知缓存
func (r *NotificationCacheRepo) DelLatest(ctx context.Context) error {
	return r.rdb.Del(ctx, latestKey).Err()
}
