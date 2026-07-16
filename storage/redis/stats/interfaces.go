package stats

import (
	"context"
	"time"
)

// StatsRepoInterface 统计计数器接口，供 stats 等服务层依赖。
type StatsRepoInterface interface {
	GetTodayCount(ctx context.Context, now time.Time) int64
	GetHourlyCounts(ctx context.Context, now time.Time) []int64
	GetTopPaths(ctx context.Context, limit int) []PathCount
	GetDailyCount(ctx context.Context, dateCompact string) int64
}
