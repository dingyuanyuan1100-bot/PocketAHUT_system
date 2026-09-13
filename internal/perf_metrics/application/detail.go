package application

import (
	"context"
	"sort"
	"time"

	"github.com/domye/campus/internal/perf_metrics/domain"
)

// QueryDetail 查询单路径/模块时序
func (s *Service) QueryDetail(ctx context.Context, name, dimension string, hours int) (*domain.DetailResponse, error) {
	hours = clampDetailHours(hours)
	endTs := time.Now().Unix()
	startTs := endTs - int64(hours)*3600

	monitoredPaths := s.getMonitoredPaths()
	if !isVisible(name, monitoredPaths) {
		return &domain.DetailResponse{Name: name, Dimension: dimension, Series: []domain.BucketPoint{}}, nil
	}

	rows, err := s.dbRepo.QueryMetrics(dimension, name, startTs, endTs)
	if err != nil {
		return nil, err
	}

	seriesMap := make(map[int64]counters, len(rows))
	for _, row := range rows {
		seriesMap[row.BucketTs] = counters{
			requestCount:   row.RequestCount,
			successCount:   row.SuccessCount,
			errorCount:     row.ErrorCount,
			totalLatencyMs: row.TotalLatencyMs,
		}
	}

	s.mergeCurrentRedisBucket(ctx, seriesMap, dimension, name, startTs, endTs)

	return &domain.DetailResponse{
		Name:      name,
		Dimension: dimension,
		Module:    resolveDetailModule(dimension, name),
		Series:    buildBucketPoints(seriesMap),
	}, nil
}

// clampDetailHours 把查询时长限制在 [1, 30天]；非正值取默认 24h。
func clampDetailHours(hours int) int {
	if hours <= 0 {
		return 24
	}
	if hours > 24*30 {
		return 24 * 30
	}
	return hours
}

// mergeCurrentRedisBucket 若当前活跃桶落在查询窗口内，用 Redis 未落盘部分覆盖同级 DB 数据。
func (s *Service) mergeCurrentRedisBucket(ctx context.Context, seriesMap map[int64]counters, dimension, name string, startTs, endTs int64) {
	redisCurrent := BucketStart(time.Now().Unix())
	if redisCurrent < startTs || redisCurrent > endTs {
		return
	}
	rc, err := s.redisRepo.GetBucket(ctx, dimension, name, redisCurrent)
	if err != nil || rc == nil {
		return
	}
	seriesMap[redisCurrent] = counters{
		requestCount:   rc.RequestCount,
		successCount:   rc.SuccessCount,
		errorCount:     rc.ErrorCount,
		totalLatencyMs: rc.TotalLatencyMs,
	}
}

// buildBucketPoints 把桶映射按时间升序展开为前端序列。
func buildBucketPoints(seriesMap map[int64]counters) []domain.BucketPoint {
	timestamps := make([]int64, 0, len(seriesMap))
	for ts := range seriesMap {
		timestamps = append(timestamps, ts)
	}
	sort.Slice(timestamps, func(i, j int) bool { return timestamps[i] < timestamps[j] })

	series := make([]domain.BucketPoint, 0, len(timestamps))
	for _, ts := range timestamps {
		c := seriesMap[ts]
		series = append(series, domain.BucketPoint{
			Ts:           ts,
			RequestCount: c.requestCount,
			SuccessCount: c.successCount,
			ErrorCount:   c.errorCount,
			SuccessRate:  calcRate(c.successCount, c.requestCount),
			AvgLatencyMs: avg(c.totalLatencyMs, c.requestCount),
		})
	}
	return series
}

// resolveDetailModule 仅对 path 维度解析所属模块，其余维度返回空串。
func resolveDetailModule(dimension, name string) string {
	if dimension != "path" {
		return ""
	}
	return ResolveModule(name)
}
