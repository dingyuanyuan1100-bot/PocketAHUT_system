package middleware

import (
	"strings"
	"sync"
	"time"

	perfdb "github.com/domye/campus/storage/database/perf_metrics"
	perfredis "github.com/domye/campus/storage/redis/perf_metrics"
	"github.com/gin-gonic/gin"
)

// perfSem 限制并发 Redis perf 协程数
var perfSem = make(chan struct{}, 200)

// monitoredPathCache 受控路径缓存，定期刷新
type monitoredPathCache struct {
	mu    sync.RWMutex
	paths []perfdb.MonitoredPath
}

func (c *monitoredPathCache) get() []perfdb.MonitoredPath {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.paths
}

func (c *monitoredPathCache) refresh(dbRepo *perfdb.Repo) {
	paths, err := dbRepo.ListMonitoredPaths()
	if err != nil || paths == nil {
		c.mu.Lock()
		c.paths = []perfdb.MonitoredPath{}
		c.mu.Unlock()
		return
	}
	c.mu.Lock()
	c.paths = paths
	c.mu.Unlock()
}

// PerfMetricsMiddleware 全量请求性能监控采集中间件
// bucketSeconds 桶粒度秒数（应与配置中 bucket_minutes * 60 一致）
func PerfMetricsMiddleware(redisRepo *perfredis.Repo, dbRepo *perfdb.Repo, bucketSeconds int64) gin.HandlerFunc {
	cache := &monitoredPathCache{}
	cache.refresh(dbRepo)

	// 每分钟刷新受控路径列表
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			cache.refresh(dbRepo)
		}
	}()

	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if shouldSkipPath(path) {
			c.Next()
			return
		}

		// 检查是否在白名单中
		if !isPathMonitored(path, cache.get()) {
			c.Next()
			return
		}

		start := time.Now()
		c.Next()

		latencyMs := time.Since(start).Milliseconds()
		status := c.Writer.Status()
		success := status < 400
		isErr := status >= 400
		bucketTs := bucketStart(time.Now().Unix(), bucketSeconds)

		select {
		case perfSem <- struct{}{}:
			go func() {
				defer func() { <-perfSem }()
				ctx := c.Request.Context()

				// L1: 路径维度
				redisRepo.RecordSample(ctx, "path", path, bucketTs, success, isErr, latencyMs)

				// L2: 模块维度
				if module := resolveModule(path); module != "" {
					redisRepo.RecordSample(ctx, "module", module, bucketTs, success, isErr, latencyMs)
				}
			}()
		default:
		}
	}
}

// ---------- 中间件内部辅助函数 ----------

func shouldSkipPath(path string) bool {
	return path == "/" ||
		strings.HasPrefix(path, "/docs") ||
		strings.HasPrefix(path, "/admin") ||
		strings.HasPrefix(path, "/assets") ||
		strings.HasPrefix(path, "/api/perf-metrics") ||
		path == "/status"
}

func isPathMonitored(path string, monitoredPaths []perfdb.MonitoredPath) bool {
	if len(monitoredPaths) == 0 {
		return true // 空表 = 全部采集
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

func resolveModule(path string) string {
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

func bucketStart(ts int64, bucketSeconds int64) int64 {
	if bucketSeconds <= 0 {
		bucketSeconds = 300
	}
	return ts - (ts % bucketSeconds)
}
