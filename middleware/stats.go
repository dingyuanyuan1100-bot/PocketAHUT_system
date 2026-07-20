package middleware

import (
	"strings"
	"time"

	"github.com/domye/campus/common"
	statsCache "github.com/domye/campus/storage/redis/stats"
	"github.com/gin-gonic/gin"
)

// statsSem 限制并发 Redis 统计协程数，防止高并发下 goroutine 泄漏
var statsSem = make(chan struct{}, 200)

// ---------- 中间件 ----------

// StatsMiddleware 全量请求自动采集中间件
// 接受 statsRepo 参数进行 Redis pipeline 计数
func StatsMiddleware(statsRepo *statsCache.StatsRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		path := c.Request.URL.Path

		// 运营管理类请求完全不计入统计
		if path == "/" || strings.HasPrefix(path, "/docs") || strings.HasPrefix(path, "/admin") || strings.HasPrefix(path, "/assets") {
			return
		}

		// Redis 计数走 pipeline，通过信号量限制并发 goroutine 数
		select {
		case statsSem <- struct{}{}:
			reqCtx := c.Request.Context()
			common.Go(func() {
				defer func() { <-statsSem }()
				statsRepo.IncrCounters(reqCtx, path, time.Now())
			})
		default:
			// 信号量已满，丢弃此次计数防止 goroutine 泄漏
		}
	}
}
