package middleware

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/domye/campus/common"
	storageRedis "github.com/domye/campus/storage/redis"
	"github.com/gin-gonic/gin"
)

// statsSem 限制并发 Redis 统计协程数，防止高并发下 goroutine 泄漏
var statsSem = make(chan struct{}, 200)

// ---------- Redis 管道计数器 ----------

func incrRedisCounters(path string) {
	rdb := storageRedis.RDB
	if rdb == nil || !storageRedis.RedisEnabled {
		return
	}

	now := time.Now()
	date := now.Format("20060102")
	hour := now.Format("15")
	ctx := context.Background()

	// 用 pipeline 批量发送 INCR 命令，减少网络 RTT
	pipe := rdb.Pipeline()
	pipe.Incr(ctx, fmt.Sprintf("stats:%s:count", date))
	pipe.Incr(ctx, fmt.Sprintf("stats:%s:pv:hour:%s", date, hour))
	pipe.Incr(ctx, fmt.Sprintf("stats:%s:path:%s", date, path))
	pipe.ZIncrBy(ctx, "stats:top:path", 1, path)
	_, _ = pipe.Exec(ctx)
}

// ---------- 中间件 ----------

// StatsMiddleware 全量请求自动采集中间件
// 仅做 Redis pipeline 计数（PV/小时/路径），不再写入 OperationLog
func StatsMiddleware() gin.HandlerFunc {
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
			common.Go(func() {
				defer func() { <-statsSem }()
				incrRedisCounters(path)
			})
		default:
			// 信号量已满，丢弃此次计数防止 goroutine 泄漏
		}
	}
}

