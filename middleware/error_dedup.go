package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/domye/campus/internal/shared"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/pkg/gopool"
	"github.com/domye/campus/pkg/logger"
	"github.com/gin-gonic/gin"
)

// errorRecord 单条聚合错误记录
type errorRecord struct {
	Path         string
	Method       string
	StatusCode   int
	ErrorCode    string // 业务错误码（UNAUTHORIZED, INTERNAL_ERROR 等）
	ErrorMessage string // 完整错误描述（优先 appErr.Error() → response body → status text）
	DurationMs   int64
	RequestID    string
	UserID       string
	ClientIP     string
	Count        int
	FirstSeen    time.Time
	LastSeen     time.Time
}

// maxBodyCaptureBytes 响应体捕获上限。
const maxBodyCaptureBytes = 4096

// maxDedupItems 去重缓存条目上限。
// 聚合键由 method+path+错误文案派生，未认证请求即可制造新 key（NoRoute 的 404 也在采集范围内），
// 无上限时一个 404 探测洪水就能在 5 分钟窗口内把 items 撑到百万级条目。
const maxDedupItems = 1000

// bodyCaptureWriter 捕获响应体的 ResponseWriter 包装。
// 捕获量超过 maxBytes 后仅透传不再拷贝，降低内存占用。
type bodyCaptureWriter struct {
	gin.ResponseWriter
	body     bytes.Buffer
	maxBytes int
}

// captureLimit 返回有效捕获上限；零值时使用默认上限（防御直接零值构造）。
func (w *bodyCaptureWriter) captureLimit() int {
	if w.maxBytes <= 0 {
		return maxBodyCaptureBytes
	}
	return w.maxBytes
}

// capture 拷贝前 maxBytes 字节到缓冲，超过上限后仅透传不再拷贝，降低内存占用。
func (w *bodyCaptureWriter) capture(data []byte) {
	remaining := w.captureLimit() - w.body.Len()
	if remaining <= 0 {
		return
	}
	if len(data) > remaining {
		_, _ = w.body.Write(data[:remaining])
		return
	}
	_, _ = w.body.Write(data)
}

func (w *bodyCaptureWriter) Write(b []byte) (int, error) {
	// 仅对错误响应（4xx/5xx）捕获响应体：成功响应无需 body 用于错误聚合，
	// 避免每个请求无谓拷贝前 4KB。Write 时 gin 已完成 WriteHeader，状态可读。
	if w.ResponseWriter.Status() >= 400 {
		w.capture(b)
	}
	return w.ResponseWriter.Write(b)
}

func (w *bodyCaptureWriter) WriteString(s string) (int, error) {
	if w.ResponseWriter.Status() >= 400 {
		w.capture([]byte(s))
	}
	return w.ResponseWriter.WriteString(s)
}

// Unwrap 暴露被包装的 ResponseWriter，供 http.ResponseController 穿透到真实 writer
// （流式响应需要按请求清除 http.Server.WriteTimeout）。
func (w *bodyCaptureWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// ErrorDedupCache 监控错误去重聚合缓存。
// 5 分钟窗口内相同路径+状态码+错误消息的错误聚合为一条（count++）。
// 每 5 分钟 flush 到 logger buffer 异步写入 DB。
// safe for concurrent calls
type ErrorDedupCache struct {
	mu       sync.Mutex
	items    map[string]*errorRecord
	maxItems int   // 0 时使用 maxDedupItems
	dropped  int64 // 达上限后丢弃的新 key 数（诊断用，仅首次丢弃时告警）
	shutdown chan struct{}
}

// itemLimit 返回有效条目上限；零值使用默认上限（防御直接零值构造）。
func (c *ErrorDedupCache) itemLimit() int {
	if c.maxItems <= 0 {
		return maxDedupItems
	}
	return c.maxItems
}

// NewErrorDedupCache 创建并启动错误去重缓存 flush 协程。
func NewErrorDedupCache() *ErrorDedupCache {
	c := &ErrorDedupCache{
		items:    make(map[string]*errorRecord),
		shutdown: make(chan struct{}),
	}
	gopool.Go(c.flushLoop)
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
	c.mu.Lock()
	defer c.mu.Unlock()

	key := errorKey(rec.Method, rec.Path, rec.StatusCode, rec.ErrorMessage)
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

	// 达上限：只丢弃新 key（既有 key 继续聚合），首次丢弃时告警一次而非静默。
	if len(c.items) >= c.itemLimit() {
		c.dropped++
		if c.dropped == 1 {
			logger.SysError(fmt.Sprintf("错误聚合已达条目上限 %d，未在榜的新错误不再计入（flush 后重置）", c.itemLimit()))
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
	items := c.items
	c.items = make(map[string]*errorRecord)
	c.mu.Unlock()

	for _, rec := range items {
		detail := c.buildDetail(rec)
		action := rec.Method + " " + rec.Path
		errMsg := rec.ErrorMessage
		if errMsg == "" {
			errMsg = http.StatusText(rec.StatusCode)
		}
		logType := mapErrorCodeToLogType(rec.ErrorCode)
		logger.Push(logger.OperationLogEntry{
			UserID:       rec.UserID,
			Username:     "",
			IP:           rec.ClientIP,
			Type:         logType,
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
		"error":       rec.ErrorMessage,
	})
	return string(b)
}

// extractErrorMsg 提取完整错误描述：优先 context error detail → 响应体 → status text
func extractErrorMsg(c *gin.Context, statusCode int, body string) string {
	if detail, ok := c.Get(string(constants.ContextKeyErrorDetail)); ok {
		if s, ok := detail.(string); s != "" && ok {
			return s
		}
	}
	if body != "" {
		var resp struct {
			Message string `json:"message"`
		}
		if err := json.Unmarshal([]byte(body), &resp); err == nil && resp.Message != "" {
			return strconv.Itoa(statusCode) + " " + http.StatusText(statusCode) + ": " + resp.Message
		}
	}
	return strconv.Itoa(statusCode) + " " + http.StatusText(statusCode)
}

// errorKey 计算错误聚合键：method + path + statusCode + errorMsg
// extractErrorCode 从 context 提取业务错误码，无则按 HTTP 状态码回退
func extractErrorCode(c *gin.Context, statusCode int) string {
	if code, ok := c.Get(string(constants.ContextKeyErrorCode)); ok {
		if s, ok := code.(string); s != "" && ok {
			return s
		}
	}
	// 无业务错误码时按 HTTP 状态码回退
	return string(apperror.HTTPStatusToErrorCode(statusCode))
}

// errorClassLogTypes 错误分类 → 操作日志类型的映射表。
// 新增错误分类时只需在此补一行，无需改动投影函数。
var errorClassLogTypes = map[apperror.ErrorClass]int{
	apperror.ErrorClassAuth:       shared.LogTypeAuthError,
	apperror.ErrorClassParam:      shared.LogTypeParamError,
	apperror.ErrorClassNotFound:   shared.LogTypeNotFoundError,
	apperror.ErrorClassRateLimit:  shared.LogTypeRateLimitError,
	apperror.ErrorClassBind:       shared.LogTypeBindError,
	apperror.ErrorClassVerifyCode: shared.LogTypeVerifyCodeError,
	apperror.ErrorClassUpstream:   shared.LogTypeUpstreamError,
	apperror.ErrorClassInternal:   shared.LogTypeInternalError,
	apperror.ErrorClassMonitor:    shared.LogTypeMonitorError,
}

// skipLogClasses 不进入监控错误日志的错误分类：登录/认证、绑定、验证码失败都是
// 用户侧可预期结果（账号密码错误、未绑定、验证码过期），高频写入只会淹没有效信号。
var skipLogClasses = map[apperror.ErrorClass]bool{
	apperror.ErrorClassAuth:       true,
	apperror.ErrorClassBind:       true,
	apperror.ErrorClassVerifyCode: true,
}

// shouldRecordError 判断该错误码是否应进入监控错误日志。
func shouldRecordError(code string) bool {
	return !skipLogClasses[apperror.Classify(apperror.ErrorCode(code))]
}

// mapErrorCodeToLogType 把 apperror 的单一分类目录投影到既有的操作日志数字命名空间；
// 未识别的分类归入监控兜底。
func mapErrorCodeToLogType(code string) int {
	logType, ok := errorClassLogTypes[apperror.Classify(apperror.ErrorCode(code))]
	if !ok {
		return shared.LogTypeMonitorError
	}
	return logType
}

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
