package notification

import (
	"context"
	"time"
)

func SetLatest(ctx context.Context, notification any, ttl time.Duration) error {
	return Default.SetLatest(ctx, notification, ttl)
}

func GetLatest(ctx context.Context, dest any) error {
	return Default.GetLatest(ctx, dest)
}

func DelLatest(ctx context.Context) error {
	return Default.DelLatest(ctx)
}
