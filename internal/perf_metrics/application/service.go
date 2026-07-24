package application

import (
	"context"
	"math"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"github.com/domye/campus/config"
	perfdb "github.com/domye/campus/storage/database/perf_metrics"
	perfredis "github.com/domye/campus/storage/redis/perf_metrics"
)

// Service 性能监控业务服务
type Service struct {
	dbRepo    *perfdb.Repo
	redisRepo *perfredis.Repo
	cfg       config.PerfMetricsConfig
}

// NewService 创建性能监控服务
func NewService(dbRepo *perfdb.Repo, redisRepo *perfredis.Repo, cfg config.PerfMetricsConfig) *Service {
	Init(int64(cfg.BucketMinutes) * 60)
	return &Service{dbRepo: dbRepo, redisRepo: redisRepo, cfg: cfg}
}

// StartFlushLoop 启动定时刷入协程
func (s *Service) StartFlushLoop(shutdown <-chan struct{}) {
	StartFlushLoop(shutdown, s.cfg, s.dbRepo, s.redisRepo)
}

// QuerySummary 查询全局概览
func (s *Service) QuerySummary(ctx context.Context) (*SummaryResponse, error) {
	endTs := time.Now().Unix()
	startTs := endTs - 24*3600

	dbAll, _ := s.dbRepo.QuerySummaryAll(startTs, endTs)
	monitoredPaths, _ := s.dbRepo.ListMonitoredPaths()

	redisCurrent := BucketStart(time.Now().Unix())
	mergeMap := mergeDBResults(dbAll)
	if redisCurrent >= startTs && redisCurrent <= endTs {
		mergeRedisBucket(ctx, s.redisRepo, "path", redisCurrent, mergeMap)
		mergeRedisBucket(ctx, s.redisRepo, "module", redisCurrent, mergeMap)
	}

	return buildSummary(mergeMap, monitoredPaths), nil
}

// QueryDetail 查询单路径/模块时序
func (s *Service) QueryDetail(ctx context.Context, name, dimension string, hours int) (*DetailResponse, error) {
	if hours <= 0 {
		hours = 24
	}
	if hours > 24*30 {
		hours = 24 * 30
	}
	endTs := time.Now().Unix()
	startTs := endTs - int64(hours)*3600

	monitoredPaths, _ := s.dbRepo.ListMonitoredPaths()
	if !isVisible(name, monitoredPaths) {
		return &DetailResponse{Name: name, Dimension: dimension, Series: []BucketPoint{}}, nil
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

	// Redis 当前桶补充（直接读已知 key，不全量扫描）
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

// ---------- 受控路径 CRUD （封装 DB 操作，handler 不接触 DB 类型） ----------

// MonitoredPathItem 受控路径视图
// 由 application 层定义，避免 handler 泄漏 perfdb.MonitoredPath
// safe for concurrent calls — 不可变值对象
type MonitoredPathItem struct {
	ID      int    `json:"id"`
	Path    string `json:"path"`
	Enabled bool   `json:"enabled"`
	Visible bool   `json:"visible"`
	Note    string `json:"note,omitempty"`
}

func toItem(p *perfdb.MonitoredPath) MonitoredPathItem {
	return MonitoredPathItem{
		ID:      p.ID,
		Path:    p.Path,
		Enabled: p.Enabled,
		Visible: p.Visible,
		Note:    p.Note,
	}
}

// ListMonitoredPaths 列显所有受控路径
func (s *Service) ListMonitoredPaths() ([]MonitoredPathItem, error) {
	paths, err := s.dbRepo.ListMonitoredPaths()
	if err != nil {
		return nil, err
	}
	items := make([]MonitoredPathItem, len(paths))
	for i, p := range paths {
		items[i] = toItem(&p)
	}
	return items, nil
}

// CreateMonitoredPath 创建受控路径，返回创建的视图
func (s *Service) CreateMonitoredPath(path string, enabled, visible bool, note string) (*MonitoredPathItem, error) {
	mp := &perfdb.MonitoredPath{
		Path:    path,
		Enabled: enabled,
		Visible: visible,
		Note:    note,
	}
	if err := s.dbRepo.CreateMonitoredPath(mp); err != nil {
		return nil, err
	}
	item := toItem(mp)
	return &item, nil
}

// UpdateMonitoredPath 更新受控路径，返回更新后的视图
func (s *Service) UpdateMonitoredPath(id int, path string, enabled, visible *bool, note string) (*MonitoredPathItem, error) {
	existing, err := s.dbRepo.GetMonitoredPath(id)
	if err != nil {
		return nil, err
	}
	if path != "" {
		existing.Path = path
	}
	if enabled != nil {
		existing.Enabled = *enabled
	}
	if visible != nil {
		existing.Visible = *visible
	}
	existing.Note = note

	if err := s.dbRepo.UpdateMonitoredPath(existing); err != nil {
		return nil, err
	}
	item := toItem(existing)
	return &item, nil
}

// DeleteMonitoredPath 删除受控路径
func (s *Service) DeleteMonitoredPath(id int) error {
	return s.dbRepo.DeleteMonitoredPath(id)
}

// ---------- 导出函数（纯逻辑，无状态依赖） ----------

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

// bucketSeconds 由 Init() 设置，atomic 保证并发安全
var bucketSeconds int64

// Init 设置桶粒度秒数，必须在任何 BucketStart 调用前由 NewService 调用。
func Init(bucketSec int64) {
	if bucketSec <= 0 {
		bucketSec = 300
	}
	atomic.StoreInt64(&bucketSeconds, bucketSec)
}

// BucketStart 计算桶对齐时间戳
func BucketStart(ts int64) int64 {
	bs := atomic.LoadInt64(&bucketSeconds)
	if bs <= 0 {
		bs = 300
	}
	return ts - (ts % bs)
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

	currentBucket := BucketStart(time.Now().Unix())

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
