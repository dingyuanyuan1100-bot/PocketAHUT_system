package stats

import (
	"context"
	"fmt"
	"time"

	"github.com/domye/campus/storage/redis"
)

// StatsRepo 统计计数器操作
type StatsRepo struct{}

func NewStatsRepo() *StatsRepo {
	return &StatsRepo{}
}

// Default 包级默认统计仓库实例
var Default = NewStatsRepo()

// IncrCounters 原子自增当日 PV、小时 PV、路径 PV、热点路径 ZSet（包级函数，供 middleware 使用）
func IncrCounters(ctx context.Context, path string, now time.Time) {
	Default.IncrCounters(ctx, path, now)
}

func (r *StatsRepo) IncrCounters(ctx context.Context, path string, now time.Time) {
	if redis.RDB == nil {
		return
	}

	date := now.Format("20060102")
	hour := now.Format("15")

	pipe := redis.RDB.Pipeline()
	pipe.Incr(ctx, fmt.Sprintf("stats:%s:count", date))
	pipe.Incr(ctx, fmt.Sprintf("stats:%s:pv:hour:%s", date, hour))
	pipe.Incr(ctx, fmt.Sprintf("stats:%s:path:%s", date, path))
	pipe.ZIncrBy(ctx, "stats:top:path", 1, path)
	_, _ = pipe.Exec(ctx)
}

// GetTodayCount 获取当日累计 PV
func (r *StatsRepo) GetTodayCount(ctx context.Context, now time.Time) int64 {
	if redis.RDB == nil {
		return 0
	}

	date := now.Format("20060102")
	n, err := redis.RDB.Get(ctx, fmt.Sprintf("stats:%s:count", date)).Int64()
	if err != nil {
		return 0
	}
	return n
}

// GetHourlyCounts 获取当日各小时 PV（24 个元素）
func (r *StatsRepo) GetHourlyCounts(ctx context.Context, now time.Time) []int64 {
	result := make([]int64, 24)
	if redis.RDB == nil {
		return result
	}

	for i := 0; i < 24; i++ {
		h, err := redis.RDB.Get(ctx,
			fmt.Sprintf("stats:%s:pv:hour:%02d", now.Format("20060102"), i)).Int64()
		if err == nil {
			result[i] = h
		}
	}
	return result
}

// GetTopPaths 获取热点路径 TOP N
func (r *StatsRepo) GetTopPaths(ctx context.Context, limit int) []PathCount {
	if redis.RDB == nil {
		return nil
	}

	paths, err := redis.RDB.ZRevRangeWithScores(ctx, "stats:top:path", 0, int64(limit-1)).Result()
	if err != nil {
		return nil
	}
	result := make([]PathCount, 0, len(paths))
	for _, z := range paths {
		result = append(result, PathCount{
			Path:  z.Member.(string),
			Count: int64(z.Score),
		})
	}
	return result
}

// GetDailyCount 获取指定日期的 PV
func (r *StatsRepo) GetDailyCount(ctx context.Context, dateCompact string) int64 {
	if redis.RDB == nil {
		return 0
	}

	n, err := redis.RDB.Get(ctx, fmt.Sprintf("stats:%s:count", dateCompact)).Int64()
	if err != nil {
		return 0
	}
	return n
}
