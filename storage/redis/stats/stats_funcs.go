package stats

import (
	"context"
	"time"
)

func IncrCounters(ctx context.Context, path string, now time.Time) {
	Default.IncrCounters(ctx, path, now)
}

func GetTodayCount(ctx context.Context, now time.Time) int64 {
	return Default.GetTodayCount(ctx, now)
}

func GetHourlyCounts(ctx context.Context, now time.Time) []int64 {
	return Default.GetHourlyCounts(ctx, now)
}

func GetTopPaths(ctx context.Context, limit int) []PathCount {
	return Default.GetTopPaths(ctx, limit)
}

func GetDailyCount(ctx context.Context, dateCompact string) int64 {
	return Default.GetDailyCount(ctx, dateCompact)
}
