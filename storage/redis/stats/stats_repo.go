package stats

import (
	"context"
	"fmt"
	"time"

	goredis "github.com/go-redis/redis/v8"
)

// StatsRepo 统计计数器操作
type StatsRepo struct {
	rdb *goredis.Client
}

// NewStatsRepo 创建统计计数器仓库
func NewStatsRepo(client *goredis.Client) *StatsRepo {
	return &StatsRepo{rdb: client}
}

func (r *StatsRepo) IncrCounters(ctx context.Context, path string, now time.Time) {
	date := now.Format("20060102")
	hour := now.Format("15")
	pipe := r.rdb.Pipeline()
	pipe.Incr(ctx, fmt.Sprintf("stats:%s:count", date))
	pipe.Incr(ctx, fmt.Sprintf("stats:%s:pv:hour:%s", date, hour))
	pipe.Incr(ctx, fmt.Sprintf("stats:%s:path:%s", date, path))
	pipe.ZIncrBy(ctx, "stats:top:path", 1, path)
	_, _ = pipe.Exec(ctx)
}

func (r *StatsRepo) GetTodayCount(ctx context.Context, now time.Time) int64 {
	date := now.Format("20060102")
	n, err := r.rdb.Get(ctx, fmt.Sprintf("stats:%s:count", date)).Int64()
	if err != nil {
		return 0
	}
	return n
}

func (r *StatsRepo) GetHourlyCounts(ctx context.Context, now time.Time) []int64 {
	date := now.Format("20060102")
	pipe := r.rdb.Pipeline()
	cmds := make([]*goredis.StringCmd, 24)
	for i := 0; i < 24; i++ {
		cmds[i] = pipe.Get(ctx, fmt.Sprintf("stats:%s:pv:hour:%02d", date, i))
	}
	_, _ = pipe.Exec(ctx)

	result := make([]int64, 24)
	for i, cmd := range cmds {
		if v, err := cmd.Int64(); err == nil {
			result[i] = v
		}
	}
	return result
}

func (r *StatsRepo) GetTopPaths(ctx context.Context, limit int) []PathCount {
	paths, err := r.rdb.ZRevRangeWithScores(ctx, "stats:top:path", 0, int64(limit-1)).Result()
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

func (r *StatsRepo) GetDailyCount(ctx context.Context, dateCompact string) int64 {
	n, err := r.rdb.Get(ctx, fmt.Sprintf("stats:%s:count", dateCompact)).Int64()
	if err != nil {
		return 0
	}
	return n
}
