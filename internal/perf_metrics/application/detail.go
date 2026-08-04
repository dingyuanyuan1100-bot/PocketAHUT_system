package application

import (
	"context"
	"sort"
	"time"

	"github.com/domye/campus/internal/perf_metrics/domain"
)

// QueryDetail 查询单路径/模块时序
func (s *Service) QueryDetail(ctx context.Context, name, dimension string, hours int) (*domain.DetailResponse, error) {
	if hours <= 0 {
		hours = 24
	}
	if hours > 24*30 {
		hours = 24 * 30
	}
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

	redisCurrent := BucketStart(time.Now().Unix())
	if redisCurrent >= startTs && redisCurrent <= endTs {
		rc, err := s.redisRepo.GetBucket(ctx, dimension, name, redisCurrent)
		if err == nil && rc != nil {
			seriesMap[redisCurrent] = counters{
				requestCount:   rc.RequestCount,
				successCount:   rc.SuccessCount,
				errorCount:     rc.ErrorCount,
				totalLatencyMs: rc.TotalLatencyMs,
			}
		}
	}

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

	module := ""
	if dimension == "path" {
		module = ResolveModule(name)
	}

	return &domain.DetailResponse{
		Name:      name,
		Dimension: dimension,
		Module:    module,
		Series:    series,
	}, nil
}
