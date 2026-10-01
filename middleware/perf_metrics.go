package middleware

import (
	"context"
	"time"

	perfapp "github.com/domye/campus/internal/perf_metrics/application"
	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/pkg/gopool"
	perfredis "github.com/domye/campus/storage/redis/perf_metrics"
	"github.com/gin-gonic/gin"
)

// PerfMetricsMiddleware 全量请求性能监控采集中间件
// 受控路径缓存由 perf_metrics service 层统一管理，中间件不再维护独立缓存。
// shutdown 用于通知后台 goroutine 退出。
func PerfMetricsMiddleware(redisRepo *perfredis.Repo, svc *perfapp.Service, shutdown <-chan struct{}) gin.HandlerFunc {
	// 错误去重缓存（5 分钟窗口聚合 HTTP 4xx/5xx 错误）
	errCache := NewErrorDedupCache()

	// 监听 shutdown 信号，关闭错误去重协程
	gopool.Go(func() {
		<-shutdown
		errCache.Stop()
	})

	// 限制并发 Redis perf 协程数
	sem := make(chan struct{}, 200)

	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if perfapp.ShouldSkipPath(path) {
			c.Next()
			return
		}

		// ponytail: sync.Pool 复用 bodyCaptureWriter（含 4KB backing array），避免每请求分配
		bw := acquireBodyCaptureWriter(c.Writer, maxBodyCaptureBytes)
		defer func() {
			// 归还前必须把 c.Writer 还原：外层 gin.Logger 在 c.Next() 返回后才读
			// c.Writer.Status()/Size()，否则读到的是已被其他请求复用的池对象。
			c.Writer = bw.ResponseWriter
			releaseBodyCaptureWriter(bw)
		}()
		c.Writer = bw

		start := time.Now()
		c.Next()

		latencyMs := time.Since(start).Milliseconds()
		status := c.Writer.Status()

		// 错误记录：所有不被 Skip 的路径的 HTTP 4xx/5xx 都写入去重缓存
		if status >= 400 {
			recordDedupError(errCache, c, bw.body.String(), path, status, latencyMs)
		}

		// 性能采样：仅受控路径写入 Redis（缓存由 service 统一管理，DB 异常时保留上次有效值）
		if !perfapp.IsPathMonitored(path, svc.GetMonitoredPaths()) {
			return
		}
		samplePerf(sem, redisRepo, path, status, latencyMs)
	}
}

// recordDedupError 把一次 HTTP 4xx/5xx 错误写入去重缓存。
func recordDedupError(errCache *ErrorDedupCache, c *gin.Context, body, path string, status int, latencyMs int64) {
	code := extractErrorCode(c, status)
	if !shouldRecordError(code) {
		return
	}
	errCache.Add(errorRecord{
		Path:         path,
		Method:       c.Request.Method,
		StatusCode:   status,
		ErrorCode:    code,
		ErrorMessage: extractErrorMsg(c, status, body),
		DurationMs:   latencyMs,
		RequestID:    c.GetString(constants.RequestIDKey),
		UserID:       GetUserID(c),
		ClientIP:     c.ClientIP(),
	})
}

// samplePerf 在并发上限内异步写入一次性能采样；并发已满时直接丢弃本次采样。
// 使用 context.Background() 而非 c.Request.Context()：该 goroutine 在请求结束后才执行，
// 请求的 context 已被取消。
func samplePerf(sem chan struct{}, redisRepo *perfredis.Repo, path string, status int, latencyMs int64) {
	select {
	case sem <- struct{}{}:
	default:
		return
	}
	if !gopool.Go(func() {
		defer func() { <-sem }()
		ctx := context.Background()
		bt := perfapp.BucketStart(time.Now().Unix())
		success := status < 400
		isErr := status >= 400
		redisRepo.RecordSample(ctx, "path", path, bt, success, isErr, latencyMs)
		if module := perfapp.ResolveModule(path); module != "" {
			redisRepo.RecordSample(ctx, "module", module, bt, success, isErr, latencyMs)
		}
	}) {
		// 协程池已满：立即归还本地信号量，否则令牌泄漏满 200 次后采样永久失效。
		<-sem
	}
}
