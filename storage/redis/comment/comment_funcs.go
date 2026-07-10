package comment

import (
	"context"
	"time"
)

func SetStats(ctx context.Context, targetType string, targetID int, stats any, ttl time.Duration) error {
	return Default.SetStats(ctx, targetType, targetID, stats, ttl)
}

func GetStats(ctx context.Context, targetType string, targetID int, dest any) error {
	return Default.GetStats(ctx, targetType, targetID, dest)
}

func DelStats(ctx context.Context, targetType string, targetID int) error {
	return Default.DelStats(ctx, targetType, targetID)
}

func InvalidateByTarget(ctx context.Context, targetType string) error {
	return Default.InvalidateByTarget(ctx, targetType)
}
