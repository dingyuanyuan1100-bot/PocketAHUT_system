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

		// 包装 ResponseWriter 以捕获响应体（仅保留前 4KB，避免大响应体全量拷贝）
		bw := &bodyCaptureWriter{ResponseWriter: c.Writer, maxBytes: maxBodyCaptureBytes}
		c.Writer = bw

		start := time.Now()
		c.Next()

		latencyMs := time.Since(start).Milliseconds()
		status := c.Writer.Status()

		// 错误记录：所有不被 Skip 的路径的 HTTP 4xx/5xx 都写入去重缓存
		if status >= 400 {
			errMsg := extractErrorMsg(c, status, bw.body.String())
			errCode := extractErrorCode(c, status)
			errCache.Add(errorRecord{
				Path:         path,
				Method:       c.Request.Method,
				StatusCode:   status,
				ErrorCode:    errCode,
				ErrorMessage: errMsg,
				DurationMs:   latencyMs,
				RequestID:    c.GetString(constants.RequestIdKey),
				UserID:       ExtractUserID(c),
				ClientIP:     c.ClientIP(),
			})
		}

		// 性能采样：仅受控路径写入 Redis（缓存由 service 统一管理，DB 异常时保留上次有效值）
		if !perfapp.IsPathMonitored(path, svc.GetMonitoredPaths()) {
			return
		}

		bt := perfapp.BucketStart(time.Now().Unix())
		success := status < 400
		isErr := status >= 400

		select {
		case sem <- struct{}{}:
			gopool.Go(func() {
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
