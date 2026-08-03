package application

import (
	"context"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/domye/campus/internal/perf_metrics/domain"
	perfdb "github.com/domye/campus/storage/database/perf_metrics"
	perfredis "github.com/domye/campus/storage/redis/perf_metrics"
)

// QuerySummary 查询全局概览
func (s *Service) QuerySummary(ctx context.Context) (*domain.SummaryResponse, error) {
	endTs := time.Now().Unix()
	startTs := endTs - 24*3600

	dbAll, err := s.dbRepo.QuerySummaryAll(startTs, endTs)
	if err != nil {
		// DB 是监控数据的主源，故障时显式报错而非静默返回空数据。
		return nil, fmt.Errorf("查询性能监控汇总失败: %w", err)
	}
	monitoredPaths := s.getMonitoredPaths()

	redisCurrent := BucketStart(time.Now().Unix())
	mergeMap := mergeDBResults(dbAll)
	if redisCurrent >= startTs && redisCurrent <= endTs {
		mergeRedisBuckets(ctx, s.redisRepo, redisCurrent, mergeMap)
	}

	return buildSummary(mergeMap, monitoredPaths), nil
}

// ---------- 聚合内部辅助 ----------

type bucketKey struct {
	dimension string
	name      string
	bucketTs  int64
}

func mergeDBResults(rows []perfdb.PerfMetric) map[bucketKey]counters {
	m := make(map[bucketKey]counters, len(rows))
	for _, row := range rows {
		key := bucketKey{dimension: row.Dimension, name: row.Name, bucketTs: row.BucketTs}
		c := m[key]
		c.requestCount += row.RequestCount
		c.successCount += row.SuccessCount
		c.errorCount += row.ErrorCount
		c.totalLatencyMs += row.TotalLatencyMs
		m[key] = c
	}
	return m
}

func mergeRedisBuckets(ctx context.Context, redisRepo *perfredis.Repo, bucketTs int64, mergeMap map[bucketKey]counters) {
	// 一次 SCAN 覆盖 path/module 两个维度，避免逐维度重复扫描 Redis keyspace
	keys, err := redisRepo.ScanBucketKeys(ctx)
	if err != nil {
		return
	}
	for _, ref := range keys {
		if ref.BucketTs != bucketTs {
			continue
		}
		rc, err := redisRepo.GetBucket(ctx, ref.Dimension, ref.Name, ref.BucketTs)
		if err != nil || rc == nil {
			continue
		}
		mergeMap[bucketKey{dimension: ref.Dimension, name: ref.Name, bucketTs: ref.BucketTs}] = counters{
			requestCount:   rc.RequestCount,
			successCount:   rc.SuccessCount,
			errorCount:     rc.ErrorCount,
			totalLatencyMs: rc.TotalLatencyMs,
		}
	}
}

func buildSummary(mergeMap map[bucketKey]counters, monitoredPaths []perfdb.MonitoredPath) *domain.SummaryResponse {
	pathTotals := map[string]counters{}
	moduleTotals := map[string]counters{}
	pathBuckets := map[string]map[int64]counters{}
	moduleBuckets := map[string]map[int64]counters{}

	for key, c := range mergeMap {
		switch key.dimension {
		case "path":
			aggMap(pathTotals, key.name, c)
			addBucket(pathBuckets, key.name, key.bucketTs, c)
		case "module":
			aggMap(moduleTotals, key.name, c)
			addBucket(moduleBuckets, key.name, key.bucketTs, c)
		}
	}

	global := counters{}
	for _, c := range pathTotals {
		global.requestCount += c.requestCount
		global.successCount += c.successCount
		global.errorCount += c.errorCount
		global.totalLatencyMs += c.totalLatencyMs
	}

	resp := &domain.SummaryResponse{
		TotalRequests: global.requestCount,
		TotalSuccess:  global.successCount,
		TotalErrors:   global.errorCount,
		SuccessRate:   calcRate(global.successCount, global.requestCount),
		AvgLatencyMs:  avg(global.totalLatencyMs, global.requestCount),
		ErrorRate:     calcRate(global.errorCount, global.requestCount),
		Paths:         make([]domain.PathSummary, 0),
		Modules:       make([]domain.ModSummary, 0),
	}

	currentBucket := BucketStart(time.Now().Unix())

	for name, total := range pathTotals {
		if total.requestCount == 0 {
			continue
		}
		if !isVisible(name, monitoredPaths) {
			continue
		}
		resp.Paths = append(resp.Paths, domain.PathSummary{
			Name:               name,
			Module:             ResolveModule(name),
			RequestCount:       total.requestCount,
			SuccessRate:        calcRate(total.successCount, total.requestCount),
			AvgLatencyMs:       avg(total.totalLatencyMs, total.requestCount),
			RecentSuccessRates: recentSuccessRates(pathBuckets[name], currentBucket, 3),
		})
	}
	sort.Slice(resp.Paths, func(i, j int) bool { return resp.Paths[i].RequestCount > resp.Paths[j].RequestCount })

	for name, total := range moduleTotals {
		if total.requestCount == 0 {
			continue
		}
		resp.Modules = append(resp.Modules, domain.ModSummary{
			Name:               name,
			RequestCount:       total.requestCount,
			SuccessRate:        calcRate(total.successCount, total.requestCount),
			AvgLatencyMs:       avg(total.totalLatencyMs, total.requestCount),
			RecentSuccessRates: recentSuccessRates(moduleBuckets[name], currentBucket, 3),
		})
	}
	sort.Slice(resp.Modules, func(i, j int) bool { return resp.Modules[i].RequestCount > resp.Modules[j].RequestCount })

	return resp
}

func aggMap(m map[string]counters, name string, c counters) {
	cur := m[name]
	cur.requestCount += c.requestCount
	cur.successCount += c.successCount
	cur.errorCount += c.errorCount
	cur.totalLatencyMs += c.totalLatencyMs
	m[name] = cur
}

func addBucket(m map[string]map[int64]counters, name string, ts int64, c counters) {
	if m[name] == nil {
		m[name] = map[int64]counters{}
	}
	cur := m[name][ts]
	cur.requestCount += c.requestCount
	cur.successCount += c.successCount
	cur.errorCount += c.errorCount
	cur.totalLatencyMs += c.totalLatencyMs
	m[name][ts] = cur
}

func recentSuccessRates(buckets map[int64]counters, currentBucket int64, limit int) []float64 {
	if len(buckets) == 0 || limit <= 0 {
		return nil
	}
	timestamps := make([]int64, 0, len(buckets))
	for ts := range buckets {
		if ts >= currentBucket {
			continue
		}
		timestamps = append(timestamps, ts)
	}
	if len(timestamps) == 0 {
		return nil
	}
	sort.Slice(timestamps, func(i, j int) bool { return timestamps[i] < timestamps[j] })
	if len(timestamps) > limit {
		timestamps = timestamps[len(timestamps)-limit:]
	}
	rates := make([]float64, len(timestamps))
	for i, ts := range timestamps {
		rates[i] = math.Round(calcRate(buckets[ts].successCount, buckets[ts].requestCount)*100) / 100
	}
	return rates
}
