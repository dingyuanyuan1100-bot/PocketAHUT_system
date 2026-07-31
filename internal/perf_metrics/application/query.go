package application

import (
	"context"
	"math"
	"sort"
	"time"

	"github.com/domye/campus/internal/perf_metrics/domain"
	"github.com/domye/campus/pkg/logger"
	perfdb "github.com/domye/campus/storage/database/perf_metrics"
	perfredis "github.com/domye/campus/storage/redis/perf_metrics"
)

// QuerySummary 查询全局概览
func (s *Service) QuerySummary(ctx context.Context) (*domain.SummaryResponse, error) {
	endTs := time.Now().Unix()
	startTs := endTs - 24*3600

	dbAll, err := s.dbRepo.QuerySummaryAll(startTs, endTs)
	if err != nil {
		logger.SysError("perf_metrics QuerySummaryAll 失败: " + err.Error())
	}
	monitoredPaths := s.getMonitoredPaths()

	redisCurrent := BucketStart(time.Now().Unix())
	mergeMap := mergeDBResults(dbAll)
	if redisCurrent >= startTs && redisCurrent <= endTs {
		mergeRedisBucket(ctx, s.redisRepo, "path", redisCurrent, mergeMap)
		mergeRedisBucket(ctx, s.redisRepo, "module", redisCurrent, mergeMap)
	}

	return buildSummary(mergeMap, monitoredPaths), nil
}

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

// ---------- 每小时聚合：每个 path 近24h 分桶 ----------

// QueryHourlySummary 返回每个监控路径近24h的每小时聚合，供前端渲染趋势条
// safe for concurrent calls
func (s *Service) QueryHourlySummary(ctx context.Context) (*domain.HourlySummaryResponse, error) {
	end := time.Now()
	start := end.Add(-24 * time.Hour)

	dbRows, err := s.dbRepo.QuerySummaryAll(start.Unix(), end.Unix())
	if err != nil {
		logger.SysError("perf_metrics QueryHourlySummary QuerySummaryAll 失败: " + err.Error())
	}

	// 按 path + hour 聚合
	m := make(map[pathHour]counters)
	for _, row := range dbRows {
		if row.Dimension != "path" {
			continue
		}
		hour := row.BucketTs - (row.BucketTs % 3600)
		k := pathHour{path: row.Name, hour: hour}
		c := m[k]
		c.requestCount += row.RequestCount
		c.successCount += row.SuccessCount
		c.errorCount += row.ErrorCount
		c.totalLatencyMs += row.TotalLatencyMs
		m[k] = c
	}

	// 合并当前活跃桶（Redis 未落盘部分）
	currentBucket := BucketStart(time.Now().Unix())
	if currentBucket >= start.Unix() {
		mergeHourlyRedis(ctx, s.redisRepo, "path", currentBucket, m)
	}

	// 按 path 汇总
	pathMap := make(map[string]*domain.HourlyPath)
	var pathOrder []string
	for k, c := range m {
		if _, ok := pathMap[k.path]; !ok {
			pathOrder = append(pathOrder, k.path)
			pathMap[k.path] = &domain.HourlyPath{Path: k.path}
		}
		p := pathMap[k.path]
		p.RequestCount += int(c.requestCount)
		p.SuccessCount += int(c.successCount)
		p.ErrorCount += int(c.errorCount)
		p.AvgLatencyMs += float64(c.totalLatencyMs)
		p.HourlyBuckets = append(p.HourlyBuckets, domain.HourlyBucket{
			Hour:         k.hour,
			RequestCount: int(c.requestCount),
			SuccessCount: int(c.successCount),
			AvgLatencyMs: float64(avg(c.totalLatencyMs, c.requestCount)),
		})
	}

	// 填充24小时桶 + 计算状态
	hourStart := start.Unix() - (start.Unix() % 3600)

	// 获取监控路径备注作为展示名称
	mpList := s.getMonitoredPaths()
	// 保留原始完整列表用于通配符匹配
	var mpPatterns []struct {
		pattern string
		note    string
	}
	for _, mp := range mpList {
		mpPatterns = append(mpPatterns, struct {
			pattern string
			note    string
		}{mp.Path, mp.Note})
	}

	var paths []domain.HourlyPath
	var respOk, respWarn, respErr int
	for _, name := range pathOrder {
		p := pathMap[name]
		p.SuccessRate = calcRate(int64(p.SuccessCount), int64(p.RequestCount))
		p.AvgLatencyMs = float64(avg(int64(p.AvgLatencyMs), int64(p.RequestCount)))
		if p.SuccessRate >= 95 {
			p.Status = "ok"
			respOk++
		} else if p.SuccessRate >= 80 {
			p.Status = "warning"
			respWarn++
		} else {
			p.Status = "error"
			respErr++
		}
		// 通过通配符匹配获取备注
		for _, mpp := range mpPatterns {
			if matchPath(p.Path, mpp.pattern) {
				p.Note = mpp.note
				break
			}
		}
		hourMap := make(map[int64]domain.HourlyBucket, len(p.HourlyBuckets))
		for _, b := range p.HourlyBuckets {
			hourMap[b.Hour] = b
		}

		// 计算需要覆盖的整点桶数（从 hourStart 到当前小时末尾）
		hourEnd := end.Unix()
		hourEnd = hourEnd - (hourEnd % 3600) + 3600
		numHours := int((hourEnd - hourStart) / 3600)

		var fullBuckets []domain.HourlyBucket
		for i := 0; i < numHours; i++ {
			h := hourStart + int64(i)*3600
			if b, ok := hourMap[h]; ok {
				fullBuckets = append(fullBuckets, b)
			} else {
				fullBuckets = append(fullBuckets, domain.HourlyBucket{Hour: h})
			}
		}
		p.HourlyBuckets = fullBuckets
		paths = append(paths, *p)
	}

	return &domain.HourlySummaryResponse{
		TotalCount:   len(paths),
		OkCount:      respOk,
		WarningCount: respWarn,
		ErrorCount:   respErr,
		Paths:        paths,
	}, nil
}

// mergeHourlyRedis 把当前活跃 Redis 桶合并到 hourly 聚合 map
func mergeHourlyRedis(ctx context.Context, repo *perfredis.Repo, dimension string, bucketTs int64, out map[pathHour]counters) {
	refs, err := repo.ScanBucketKeysByDimension(ctx, dimension)
	if err != nil {
		return
	}
	for _, ref := range refs {
		if ref.BucketTs != bucketTs {
			continue
		}
		rc, err := repo.GetBucket(ctx, ref.Dimension, ref.Name, ref.BucketTs)
		if err != nil || rc == nil || rc.RequestCount == 0 {
			continue
		}
		hour := bucketTs - (bucketTs % 3600)
		k := pathHour{path: ref.Name, hour: hour}
		c := out[k]
		c.requestCount += rc.RequestCount
		c.successCount += rc.SuccessCount
		c.errorCount += rc.ErrorCount
		c.totalLatencyMs += rc.TotalLatencyMs
		out[k] = c
	}
}

// ---------- 每小时聚合：每个 path 近24h 分桶 ----------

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

func mergeRedisBucket(ctx context.Context, redisRepo *perfredis.Repo, dimension string, bucketTs int64, mergeMap map[bucketKey]counters) {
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
