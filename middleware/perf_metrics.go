package middleware

import (
	"context"
	"sync"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/pkg/constants"
	perfapp "github.com/domye/campus/internal/perf_metrics/application"
	perfdb "github.com/domye/campus/storage/database/perf_metrics"
	perfredis "github.com/domye/campus/storage/redis/perf_metrics"
	"github.com/gin-gonic/gin"
)

// PerfMetricsMiddleware 全量请求性能监控采集中间件
// shutdown 用于通知后台 goroutine 退出
func PerfMetricsMiddleware(redisRepo *perfredis.Repo, dbRepo *perfdb.Repo, shutdown <-chan struct{}) gin.HandlerFunc {
	cache := &monitoredPathCache{}
	cache.refresh(dbRepo)

	// 错误去重缓存（5 分钟窗口聚合 HTTP 4xx/5xx 错误）
	errCache := NewErrorDedupCache()

	// 每分钟刷新受控路径列表 + 监听 shutdown 信号
	common.Go(func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				cache.refresh(dbRepo)
			case <-shutdown:
				errCache.Stop()
				return
			}
		}
	})

	// 限制并发 Redis perf 协程数
	sem := make(chan struct{}, 200)

	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if perfapp.ShouldSkipPath(path) {
			c.Next()
			return
		}

		// 包装 ResponseWriter 以捕获响应体
		bw := &bodyCaptureWriter{ResponseWriter: c.Writer}
		c.Writer = bw

		start := time.Now()
		c.Next()

		latencyMs := time.Since(start).Milliseconds()
		status := c.Writer.Status()

		// 错误记录：所有不被 Skip 的路径的 HTTP 4xx/5xx 都写入去重缓存
		if status >= 400 {
			errMsg := extractErrorMsg(c, status, bw.body.String())
			errCache.Add(errorRecord{
				Path:         path,
				Method:       c.Request.Method,
				StatusCode:   status,
				ErrorMessage: errMsg,
				DurationMs:   latencyMs,
				RequestID:    c.GetString(constants.RequestIdKey),
				UserID:       ExtractUserID(c),
				ClientIP:     c.ClientIP(),
			})
		}

		// 性能采样：仅受控路径写入 Redis
		if !perfapp.IsPathMonitored(path, cache.get()) {
			return
		}

		bt := perfapp.BucketStart(time.Now().Unix())
		success := status < 400
		isErr := status >= 400

		select {
		case sem <- struct{}{}:
			common.Go(func() {
				defer func() { <-sem }()
				// 使用 context.Background() 而非 c.Request.Context()，
				// 因为该 goroutine 在请求结束后才执行，请求的 context 已被取消。
				ctx := context.Background()
				redisRepo.RecordSample(ctx, "path", path, bt, success, isErr, latencyMs)
				if module := perfapp.ResolveModule(path); module != "" {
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
