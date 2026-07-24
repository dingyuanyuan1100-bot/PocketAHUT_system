package perfmetrics

import (
	"context"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/domye/campus/config"
	perfdb "github.com/domye/campus/storage/database/perf_metrics"
	perfredis "github.com/domye/campus/storage/redis/perf_metrics"
)

// ---------- 导出函数 ----------

// Record 记录一次采样到 Redis 桶（中间件调用），dimension 为 "path" 或 "module"
func Record(ctx context.Context, redisRepo *perfredis.Repo, dimension, name string, latencyMs int64, success, isErr bool) {
	bt := bucketStart(time.Now().Unix())
	redisRepo.RecordSample(ctx, dimension, name, bt, success, isErr, latencyMs)
}

// ResolveModule 从请求路径中提取模块名：/api/{module}/... → module
func ResolveModule(path string) string {
	if !strings.HasPrefix(path, "/api/") {
		return ""
	}
	trimmed := strings.TrimPrefix(path, "/api/")
	parts := strings.SplitN(trimmed, "/", 2)
	if len(parts) > 0 && parts[0] != "" {
		return parts[0]
	}
	return ""
}

// QuerySummary 查询全局概览
func QuerySummary(ctx context.Context, dbRepo *perfdb.Repo, redisRepo *perfredis.Repo, monitoredPaths []perfdb.MonitoredPath) (*SummaryResponse, error) {
	endTs := time.Now().Unix()
	startTs := endTs - 24*3600

	dbAll, _ := dbRepo.QuerySummaryAll(startTs, endTs)

	redisCurrent := bucketStart(time.Now().Unix())
	mergeMap := mergeDBResults(dbAll)
	if redisCurrent >= startTs && redisCurrent <= endTs {
		mergeRedisBucket(ctx, redisRepo, "path", redisCurrent, mergeMap)
		mergeRedisBucket(ctx, redisRepo, "module", redisCurrent, mergeMap)
	}

	return buildSummary(mergeMap, monitoredPaths), nil
}

// QueryDetail 查询单路径/模块时序
func QueryDetail(ctx context.Context, dbRepo *perfdb.Repo, redisRepo *perfredis.Repo, name, dimension string, hours int, monitoredPaths []perfdb.MonitoredPath) (*DetailResponse, error) {
	if hours <= 0 {
		hours = 24
	}
	if hours > 24*30 {
		hours = 24 * 30
	}
	endTs := time.Now().Unix()
	startTs := endTs - int64(hours)*3600

	if !isVisible(name, monitoredPaths) {
		return &DetailResponse{Name: name, Dimension: dimension, Series: []BucketPoint{}}, nil
	}

	rows, err := dbRepo.QueryMetrics(dimension, name, startTs, endTs)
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

	// Redis 当前桶补充（直接读已知 key，不全量扫描）
	redisCurrent := bucketStart(time.Now().Unix())
	if redisCurrent >= startTs && redisCurrent <= endTs {
		rc, err := redisRepo.GetBucket(ctx, dimension, name, redisCurrent)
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

	series := make([]BucketPoint, 0, len(timestamps))
	for _, ts := range timestamps {
		c := seriesMap[ts]
		series = append(series, BucketPoint{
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

	return &DetailResponse{
		Name:      name,
		Dimension: dimension,
		Module:    module,
		Series:    series,
	}, nil
}

// IsPathMonitored 检查路径是否应该被采集
func IsPathMonitored(path string, monitoredPaths []perfdb.MonitoredPath) bool {
	if len(monitoredPaths) == 0 {
		return true
	}
	for _, mp := range monitoredPaths {
		if !mp.Enabled {
			continue
		}
		if matchPath(path, mp.Path) {
			return true
		}
	}
	return false
}

// ShouldSkipPath 检查是否应该跳过采集
func ShouldSkipPath(path string) bool {
	return path == "/" ||
		strings.HasPrefix(path, "/docs") ||
		strings.HasPrefix(path, "/admin") ||
		strings.HasPrefix(path, "/assets") ||
		strings.HasPrefix(path, "/api/perf-metrics") ||
		path == "/status"
}

// ---------- 导出辅助函数 ----------

// bucketSeconds 缓存计算值，避免每次调用读全局 config（含锁开销）
var bucketSeconds int64

func init() {
	bucketSeconds = int64(config.GetConfig().PerfMetrics.BucketMinutes * 60)
	if bucketSeconds <= 0 {
		bucketSeconds = 300
	}
}

// BucketStart 计算桶对齐时间戳
func BucketStart(ts int64) int64 {
	return ts - (ts % bucketSeconds)
}

// bucketStart 内部版本
func bucketStart(ts int64) int64 {
	return ts - (ts % bucketSeconds)
}

// ---------- 内部辅助 ----------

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

func mergeRedisBucket(ctx context.Context, redisRepo *perfredis.Repo, dimension string, bucketTs int64, mergeMap map[bucketKey]counters) {
	// 仅扫描匹配 dimension 的 key，避免全量扫描
	keys, err := redisRepo.ScanBucketKeysByDimension(ctx, dimension)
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

type bucketKey struct {
	dimension string
	name      string
	bucketTs  int64
}

func buildSummary(mergeMap map[bucketKey]counters, monitoredPaths []perfdb.MonitoredPath) *SummaryResponse {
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

	resp := &SummaryResponse{
		TotalRequests: global.requestCount,
		TotalSuccess:  global.successCount,
		TotalErrors:   global.errorCount,
		SuccessRate:   calcRate(global.successCount, global.requestCount),
		AvgLatencyMs:  avg(global.totalLatencyMs, global.requestCount),
		ErrorRate:     calcRate(global.errorCount, global.requestCount),
		Paths:         make([]PathSummary, 0),
		Modules:       make([]ModSummary, 0),
	}

	currentBucket := bucketStart(time.Now().Unix())

	for name, total := range pathTotals {
		if total.requestCount == 0 {
			continue
		}
		if !isVisible(name, monitoredPaths) {
			continue
		}
		resp.Paths = append(resp.Paths, PathSummary{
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
		resp.Modules = append(resp.Modules, ModSummary{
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

func calcRate(part, total int64) float64 {
	if total <= 0 {
		return 0
	}
	return float64(part) / float64(total) * 100
}

func avg(sum, count int64) int64 {
	if count <= 0 {
		return 0
	}
	return sum / count
}

// matchPath 检查 path 是否匹配 pattern（支持通配符 *）
func matchPath(path, pattern string) bool {
	if pattern == "*" {
		return true
	}
	if strings.HasSuffix(pattern, "/*") {
		prefix := strings.TrimSuffix(pattern, "/*")
		return strings.HasPrefix(path, prefix)
	}
	if strings.HasSuffix(pattern, "/**") {
		prefix := strings.TrimSuffix(pattern, "/**")
		return strings.HasPrefix(path, prefix)
	}
	return path == pattern
}

// isVisible 检查路径是否在受控列表中可见
func isVisible(name string, monitoredPaths []perfdb.MonitoredPath) bool {
	if len(monitoredPaths) == 0 {
		return true
	}
	for _, mp := range monitoredPaths {
		if !mp.Visible {
			continue
		}
		if matchPath(name, mp.Path) {
			return true
		}
	}
	return false
}
