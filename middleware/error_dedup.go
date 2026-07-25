package middleware

import (
	"encoding/json"
	"hash/fnv"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/logger"
	"github.com/domye/campus/pkg/constants"
	logDB "github.com/domye/campus/storage/database/log"
	"github.com/gin-gonic/gin"
)

// errorRecord 单条聚合错误记录
type errorRecord struct {
	Path       string
	Method     string
	StatusCode int
	DurationMs int64
	RequestID  string
	UserID     string
	ClientIP   string
	Count      int
	FirstSeen  time.Time
	LastSeen   time.Time
}

// ErrorDedupCache 监控错误去重聚合缓存。
// 5 分钟窗口内相同路径+状态码+错误消息的错误聚合为一条（count++）。
// 每 5 分钟 flush 到 logger buffer 异步写入 DB。
// safe for concurrent calls
type ErrorDedupCache struct {
	mu       sync.Mutex
	items    map[string]*errorRecord
	shutdown chan struct{}
}

// NewErrorDedupCache 创建并启动错误去重缓存 flush 协程。
func NewErrorDedupCache() *ErrorDedupCache {
	c := &ErrorDedupCache{
		items:    make(map[string]*errorRecord),
		shutdown: make(chan struct{}),
	}
	common.Go(c.flushLoop)
	return c
}

// Stop 优雅停止 flush 协程（最后一次 flush 后退出）。
// 先同步 flush 一次确保未设 flushLoop 时也能写入，再通知协程退出。
func (c *ErrorDedupCache) Stop() {
	c.flush()
	close(c.shutdown)
}

// Add 非阻塞加入一条错误记录，相同 key 自动聚合。
// 调用方应确保 rec 的关键字段（Method/Path/StatusCode）已填充。
func (c *ErrorDedupCache) Add(rec errorRecord) {
	common.SysLog("[MONITOR-ERROR-DEBUG] Add called: " + rec.Method + " " + rec.Path + " status=" + strconv.Itoa(rec.StatusCode))

	c.mu.Lock()
	defer c.mu.Unlock()

	key := errorKey(rec.Method, rec.Path, rec.StatusCode, "")
	existing, ok := c.items[key]
	if ok {
		existing.Count++
		existing.LastSeen = time.Now()
		// 平滑平均耗时
		total := existing.DurationMs*int64(existing.Count-1) + rec.DurationMs
		existing.DurationMs = total / int64(existing.Count)
		if rec.UserID != "" {
			existing.UserID = rec.UserID
		}
		return
	}

	rec.Count = 1
	rec.FirstSeen = time.Now()
	rec.LastSeen = time.Now()
	c.items[key] = &rec
}

// flushLoop 定时 flush：首次 30 秒快速出数，之后每 5 分钟
func (c *ErrorDedupCache) flushLoop() {
	const flushInterval = 5 * time.Minute
	// NewTimer 创建时即刻开始计时，第一次触发在 30 秒后
	timer := time.NewTimer(30 * time.Second)
	defer timer.Stop()

	for {
		select {
		case <-timer.C:
			c.flush()
			timer.Reset(flushInterval)
		case <-c.shutdown:
			c.flush()
			return
		}
	}
}

// flush 当前桶内所有记录写入 logger buffer
func (c *ErrorDedupCache) flush() {
	c.mu.Lock()
	if len(c.items) == 0 {
		c.mu.Unlock()
		return
	}
	common.SysLog("[MONITOR-ERROR-DEBUG] flush: " + strconv.Itoa(len(c.items)) + " items")
	items := c.items
	c.items = make(map[string]*errorRecord)
	c.mu.Unlock()

	for _, rec := range items {
		detail := c.buildDetail(rec)
		action := rec.Method + " " + rec.Path
		errMsg := ErrorMessageFromStatus(rec.StatusCode)
		logger.Push(logDB.OperationLog{
			UserID:       rec.UserID,
			Username:     "",
			IP:           rec.ClientIP,
			Type:         constants.LogTypeMonitorError,
			Action:       action,
			Detail:       detail,
			Success:      0,
			ErrorMessage: &errMsg,
			Duration:     rec.DurationMs,
		})
	}
}

func (c *ErrorDedupCache) buildDetail(rec *errorRecord) string {
	b, _ := json.Marshal(map[string]interface{}{
		"count":       rec.Count,
		"first_seen":  rec.FirstSeen.Format(time.RFC3339),
		"last_seen":   rec.LastSeen.Format(time.RFC3339),
		"source_ip":   rec.ClientIP,
		"request_id":  rec.RequestID,
		"method":      rec.Method,
		"status_code": rec.StatusCode,
	})
	return string(b)
}

// ExtractUserID 从 gin Context 中提取用户 ID（空字符串表示未认证）。
func ExtractUserID(c *gin.Context) string {
	if uid, ok := c.Get(ContextKeyUserID); ok {
		if s, ok := uid.(string); ok {
			return s
		}
	}
	return ""
}

// ErrorMessageFromStatus 根据 HTTP 状态码返回简略错误消息。
func ErrorMessageFromStatus(statusCode int) string {
	if text := http.StatusText(statusCode); text != "" {
		return text
	}
	return "Unknown Error"
}

// errorKey 计算错误聚合键：method + path + statusCode + errorMsg
func errorKey(method, path string, statusCode int, errorMsg string) string {
	h := fnv.New64a()
	_, _ = h.Write([]byte(method))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(path))
	_, _ = h.Write([]byte{0})
	h.Write([]byte{byte(statusCode >> 24), byte(statusCode >> 16), byte(statusCode >> 8), byte(statusCode)})
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(errorMsg))
	return string(h.Sum(nil))
}
