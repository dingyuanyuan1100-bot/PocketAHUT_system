package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/model"
	"github.com/domye/campus/service"
	"github.com/gin-gonic/gin"
)

// ---------- 批量日志处理器 ----------

var logBatchCh = make(chan model.OperationLog, 2048) // 缓冲通道，防积压

func init() {
	go logBatchWorker()
}

func logBatchWorker() {
	const (
		batchSize    = 100           // 每 100 条批量写入一次
		flushInterval = 500 * time.Millisecond // 最长 500ms 必须写入
	)
	buf := make([]model.OperationLog, 0, batchSize)
	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	for {
		select {
		case entry := <-logBatchCh:
			buf = append(buf, entry)
			if len(buf) >= batchSize {
				flushLogs(buf)
				buf = buf[:0]
			}
		case <-ticker.C:
			if len(buf) > 0 {
				flushLogs(buf)
				buf = buf[:0]
			}
		}
	}
}

func flushLogs(logs []model.OperationLog) {
	if len(logs) == 0 {
		return
	}
	// 批量插入，丢失不影响核心业务，只记 error 不 panic
	if err := model.BatchCreateOperationLogs(logs); err != nil {
		common.SysError(fmt.Sprintf("批量写入操作日志失败(%d条): %v", len(logs), err))
	}
}

// ---------- 响应体捕获 ----------

type bodyWriter struct {
	gin.ResponseWriter
	body bytes.Buffer
}

func (w *bodyWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

// ---------- Redis 管道计数器 ----------

func incrRedisCounters(userID, ip, path string) {
	rdb := common.RDB
	if rdb == nil || !common.RedisEnabled {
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
	if userID != "" {
		pipe.Incr(ctx, fmt.Sprintf("stats:%s:user:%s", date, userID))
	}
	pipe.Incr(ctx, fmt.Sprintf("stats:%s:ip:%s", date, ip))
	pipe.Incr(ctx, fmt.Sprintf("stats:%s:path:%s", date, path))
	pipe.ZIncrBy(ctx, "stats:top:path", 1, path)
	pipe.ZIncrBy(ctx, "stats:top:ip", 1, ip)
	_, _ = pipe.Exec(ctx)
}

// ---------- 中间件 ----------

// StatsMiddleware 全量请求自动采集中间件
// 异步批量写入 OperationLog + Redis pipeline 计数，高并发下不阻塞请求
func StatsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		bw := &bodyWriter{ResponseWriter: c.Writer}
		c.Writer = bw

		c.Next()

		duration := time.Since(start).Milliseconds()
		userID := GetUserID(c)
		username := ""
		if u, exists := c.Get(ContextKeyUsername); exists {
			username = u.(string)
		}
		clientIP := c.ClientIP()
		path := c.Request.URL.Path
		method := c.Request.Method

		if strings.HasPrefix(path, "/docs") {
			return
		}

		// 提取业务状态
		success, errMsg := parseResponse(bw.body.Bytes())

		queryParams := c.Request.URL.RawQuery
		detail := fmt.Sprintf(`{"path":"%s","method":"%s"}`, path, method)
		if queryParams != "" {
			detail = fmt.Sprintf(`{"path":"%s","method":"%s","query":"%s"}`, path, method, queryParams)
		}

		opType := pathToOpType(path)
		action := pathToAction(method, path)

		// OperationLog 推入缓冲通道（非阻塞，满则丢弃）
		select {
		case logBatchCh <- model.OperationLog{
			UserID:       userID,
			Username:     username,
			IP:           clientIP,
			Type:         int(opType),
			Action:       action,
			Detail:       detail,
			Success:      success,
			ErrorMessage: errMsg,
			Duration:     duration,
			CreatedAt:    time.Now(),
		}:
		default:
			// 缓冲已满，丢弃此条日志（防背压）
		}

		// Redis 计数走 pipeline（仅在压力大时丢）
		go incrRedisCounters(userID, clientIP, path)
	}
}

// ---------- URL → 操作映射 ----------

func pathToOpType(path string) service.OpType {
	if strings.HasPrefix(path, "/user") {
		return service.OpTypeUser
	}
	if strings.HasPrefix(path, "/dorm") {
		return service.OpTypeDorm
	}
	if strings.HasPrefix(path, "/jwxt") {
		return service.OpTypeJwxt
	}
	if strings.HasPrefix(path, "/vpn") || strings.HasPrefix(path, "/vpncas") {
		return service.OpTypeVpnCas
	}
	if strings.HasPrefix(path, "/electricity") {
		return service.OpTypeElectricity
	}
	if strings.HasPrefix(path, "/classroom") {
		return service.OpTypeClassroom
	}
	if strings.HasPrefix(path, "/laundry") {
		return service.OpTypeLaundry
	}
	if strings.HasPrefix(path, "/news") {
		return service.OpTypeNews
	}
	if strings.HasPrefix(path, "/stats") {
		return service.OpTypeUser
	}
	return service.OpTypeUser
}

func pathToAction(method, path string) string {
	path = strings.TrimSuffix(path, "/")
	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
	if len(parts) <= 1 {
		return method + "_" + path
	}
	lastTwo := strings.Join(parts[len(parts)-2:], "_")
	return method + "_" + lastTwo
}

// ---------- 工具函数 ----------

func parseResponse(body []byte) (int, string) {
	if len(body) == 0 {
		return 1, ""
	}
	var resp common.Response
	if err := json.Unmarshal(body, &resp); err != nil {
		return 1, ""
	}
	if resp.Code == 200 {
		return 1, ""
	}
	return 0, resp.Message
}
