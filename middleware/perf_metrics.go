package middleware

import (
	"sync"
	"time"

	"github.com/domye/campus/common"
	perfmetrics "github.com/domye/campus/internal/perf_metrics"
	perfdb "github.com/domye/campus/storage/database/perf_metrics"
	perfredis "github.com/domye/campus/storage/redis/perf_metrics"
	"github.com/gin-gonic/gin"
)

// PerfMetricsMiddleware 全量请求性能监控采集中间件
// shutdown 用于通知后台 goroutine 退出
func PerfMetricsMiddleware(redisRepo *perfredis.Repo, dbRepo *perfdb.Repo, shutdown <-chan struct{}) gin.HandlerFunc {
	cache := &monitoredPathCache{}
	cache.refresh(dbRepo)

	// 每分钟刷新受控路径列表，通过 shutdown 信号退出
	common.Go(func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				cache.refresh(dbRepo)
			case <-shutdown:
				return
			}
		}
	})

	// 限制并发 Redis perf 协程数
	sem := make(chan struct{}, 200)

	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if perfmetrics.ShouldSkipPath(path) {
			c.Next()
			return
		}

		if !perfmetrics.IsPathMonitored(path, cache.get()) {
			c.Next()
			return
		}

		start := time.Now()
		c.Next()

		latencyMs := time.Since(start).Milliseconds()
		status := c.Writer.Status()
		success := status < 400
		isErr := status >= 400
		bt := perfmetrics.BucketStart(time.Now().Unix())

		select {
		case sem <- struct{}{}:
			common.Go(func() {
				defer func() { <-sem }()
				ctx := c.Request.Context()
				redisRepo.RecordSample(ctx, "path", path, bt, success, isErr, latencyMs)
				if module := perfmetrics.ResolveModule(path); module != "" {
					redisRepo.RecordSample(ctx, "module", module, bt, success, isErr, latencyMs)
				}
			})
		default:
		}
	}
}

// ---------- 中间件内部辅助 ----------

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
