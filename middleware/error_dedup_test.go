package middleware

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/domye/campus/pkg/constants"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// ---------- ErrorDedupCache ----------

func newTestCache() *ErrorDedupCache {
	return &ErrorDedupCache{
		items:    make(map[string]*errorRecord),
		shutdown: make(chan struct{}),
	}
}

// newTestCacheWithLimit 构造带条目上限的缓存（用于验证内存上界）。
func newTestCacheWithLimit(maxItems int) *ErrorDedupCache {
	return &ErrorDedupCache{
		items:    make(map[string]*errorRecord),
		maxItems: maxItems,
		shutdown: make(chan struct{}),
	}
}

// TestErrorDedupCache_DropsNewKeysAtItemLimit 验证达条目上限后不再增长，
// 且已在榜的 key 仍继续聚合（回归：此前 items 无上限，未认证 404 探测可撑爆内存）。
func TestErrorDedupCache_DropsNewKeysAtItemLimit(t *testing.T) {
	c := newTestCacheWithLimit(2)
	c.Add(errorRecord{Path: "/api/a", Method: "GET", StatusCode: 404})
	c.Add(errorRecord{Path: "/api/b", Method: "GET", StatusCode: 404})
	c.Add(errorRecord{Path: "/api/c", Method: "GET", StatusCode: 404})

	require.Len(t, c.items, 2, "达上限后条目数不应继续增长")
	require.Equal(t, int64(1), c.dropped, "被丢弃的新 key 应计数")

	c.Add(errorRecord{Path: "/api/a", Method: "GET", StatusCode: 404})
	require.Equal(t, 2, c.items[errorKey("GET", "/api/a", 404, "")].Count)
	require.Equal(t, int64(1), c.dropped, "既有 key 的聚合不应被上限拦下")
}

// TestErrorDedupCache_DefaultLimit 零值构造时使用默认上限。
func TestErrorDedupCache_DefaultLimit(t *testing.T) {
	require.Equal(t, maxDedupItems, newTestCache().itemLimit())
	require.Equal(t, 2, newTestCacheWithLimit(2).itemLimit())
}

func TestErrorDedupCache_AddAndFlush(t *testing.T) {
	c := newTestCache()
	c.Add(errorRecord{Path: "/api/test", Method: "GET", StatusCode: 500, DurationMs: 100, ClientIP: "1.2.3.4"})
	c.Add(errorRecord{Path: "/api/test", Method: "POST", StatusCode: 400, DurationMs: 50, ClientIP: "5.6.7.8"})

	require.Len(t, c.items, 2)
}

func TestErrorDedupCache_DedupAggregation(t *testing.T) {
	c := newTestCache()
	c.Add(errorRecord{Path: "/api/test", Method: "GET", StatusCode: 500, DurationMs: 100, ClientIP: "1.2.3.4"})
	c.Add(errorRecord{Path: "/api/test", Method: "GET", StatusCode: 500, DurationMs: 200, ClientIP: "9.9.9.9"})

	require.Len(t, c.items, 1, "相同方法+路径+状态码应聚合为一条")

	rec := c.items[errorKey("GET", "/api/test", 500, "")]
	require.NotNil(t, rec)
	require.Equal(t, 2, rec.Count, "count 应累加")
	require.Equal(t, int64(150), rec.DurationMs, "耗时应取平均")
}

func TestErrorDedupCache_SeparateErrors(t *testing.T) {
	c := newTestCache()
	c.Add(errorRecord{Path: "/api/a", Method: "GET", StatusCode: 500})
	c.Add(errorRecord{Path: "/api/b", Method: "GET", StatusCode: 500})
	c.Add(errorRecord{Path: "/api/a", Method: "POST", StatusCode: 500})
	c.Add(errorRecord{Path: "/api/a", Method: "GET", StatusCode: 400})

	require.Len(t, c.items, 4, "不同路径/方法/状态码应各自独立")
}

func TestErrorDedupCache_FlushClearsItems(t *testing.T) {
	c := newTestCache()
	c.Add(errorRecord{Path: "/api/test", Method: "GET", StatusCode: 500})
	c.flush()
	require.Empty(t, c.items, "flush 后 items 应为空")
}

func TestErrorDedupCache_ConcurrentAdd(t *testing.T) {
	c := newTestCache()
	var wg sync.WaitGroup
	n := 50
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Add(errorRecord{Path: "/api/concurrent", Method: "GET", StatusCode: 500})
		}()
	}
	wg.Wait()

	require.Len(t, c.items, 1, "并发添加相同 key 应只聚合为一条")
	require.Equal(t, n, c.items[errorKey("GET", "/api/concurrent", 500, "")].Count)
}

func TestErrorDedupCache_ConcurrentAddDifferentKeys(t *testing.T) {
	c := newTestCache()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			c.Add(errorRecord{
				Path:       "/api/item",
				Method:     "GET",
				StatusCode: 400 + i,
			})
		}(i)
	}
	wg.Wait()

	require.Len(t, c.items, 20, "不同状态码应各自独立")
}

func TestErrorDedupCache_StopFlushesRemaining(t *testing.T) {
	c := newTestCache()
	c.Add(errorRecord{Path: "/api/test", Method: "GET", StatusCode: 500})

	// Stop 会调用 flush 然后退出协程
	go func() {
		time.Sleep(50 * time.Millisecond)
		c.Stop()
	}()

	// 阻塞直到 shutdown 被 close
	select {
	case <-c.shutdown:
		require.Empty(t, c.items, "stop 后 items 应为空")
	case <-time.After(2 * time.Second):
		t.Fatal("stop 超时")
	}
}

func TestErrorDedupCache_EmptyFlushNoPanic(t *testing.T) {
	c := newTestCache()
	require.NotPanics(t, c.flush, "空缓存 flush 不应 panic")
	require.NotPanics(t, c.Stop, "空缓存 stop 不应 panic")
}

// ---------- shouldRecordError / recordDedupError ----------

// TestShouldRecordError_SkipsUserSideFailures 用户侧可预期失败（登录/绑定/验证码）不写入监控错误日志。
func TestShouldRecordError_SkipsUserSideFailures(t *testing.T) {
	skipped := []string{"NOT_BOUND", "BIND_FAILED", "ALREADY_BOUND", "LOGIN_FAILED", "UNAUTHORIZED", "VERIFY_CODE_INVALID", "VERIFY_CODE_EXPIRED"}
	for _, code := range skipped {
		require.False(t, shouldRecordError(code), "%s 不应入库", code)
	}

	recorded := []string{"UPSTREAM_ERROR", "INTERNAL_ERROR", "INVALID_PARAM", "NOT_FOUND", "RATE_LIMITED", "UNKNOWN_CODE"}
	for _, code := range recorded {
		require.True(t, shouldRecordError(code), "%s 应入库", code)
	}
}

// TestRecordDedupError_SkipsBindError 绑定类错误不进入去重缓存，其它错误照常采集。
func TestRecordDedupError_SkipsBindError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cache := newTestCache()
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/api/bind", nil)

	c.Set(string(constants.ContextKeyErrorCode), "NOT_BOUND")
	recordDedupError(cache, c, "", "/api/bind", http.StatusBadRequest, 10)
	require.Empty(t, cache.items, "绑定类错误不应进入去重缓存")

	c.Set(string(constants.ContextKeyErrorCode), "UPSTREAM_ERROR")
	recordDedupError(cache, c, "", "/api/bind", http.StatusInternalServerError, 10)
	require.Len(t, cache.items, 1, "上游错误应照常采集")
}

// ---------- GetUserID ----------

func TestGetUserID_FromContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(nil)
	c.Set(ContextKeyUserID, "u12345")

	uid := GetUserID(c)
	require.Equal(t, "u12345", uid)
}

func TestGetUserID_Missing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(nil)

	uid := GetUserID(c)
	require.Empty(t, uid)
}

// ---------- errorKey ----------

func TestErrorKey_Deterministic(t *testing.T) {
	k1 := errorKey("GET", "/api/test", 500, "timeout")
	k2 := errorKey("GET", "/api/test", 500, "timeout")
	require.Equal(t, k1, k2, "相同输入应产生相同 key")
}

func TestErrorKey_DifferentInputsDiffer(t *testing.T) {
	keys := []string{
		errorKey("GET", "/api/test", 500, ""),
		errorKey("POST", "/api/test", 500, ""),
		errorKey("GET", "/api/other", 500, ""),
		errorKey("GET", "/api/test", 400, ""),
	}
	seen := make(map[string]bool, len(keys))
	for _, k := range keys {
		require.False(t, seen[k], "key 不应重复: %s", k)
		seen[k] = true
	}
}

// ---------- bodyCaptureWriter ----------

func newTestBodyWriter(maxBytes int) *bodyCaptureWriter {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	w := &bodyCaptureWriter{ResponseWriter: c.Writer, maxBytes: maxBytes}
	// 捕获仅在错误响应（>=400）时生效，测试统一构造 500 场景。
	c.Writer.WriteHeader(http.StatusInternalServerError)
	return w
}

// TestBodyCaptureWriter_DoesNotCaptureSuccess 验证成功响应不捕获响应体。
func TestBodyCaptureWriter_DoesNotCaptureSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	w := &bodyCaptureWriter{ResponseWriter: c.Writer, maxBytes: maxBodyCaptureBytes}

	_, err := w.Write([]byte(`{"code":200,"message":"success"}`))
	require.NoError(t, err)
	require.Empty(t, w.body.String(), "成功响应不应捕获响应体")
}

// TestBodyCaptureWriter_Truncates 验证捕获超限时仅保留前 maxBytes 字节且透传不受影响。
func TestBodyCaptureWriter_Truncates(t *testing.T) {
	w := newTestBodyWriter(16)

	// 三次写入总计 24 字节，捕获应截断为 16 字节
	_, err := w.Write([]byte("0123456789abcdef")) // 16 字节，恰好填满
	require.NoError(t, err)
	_, err = w.Write([]byte("GHIJKLMN")) // 超限部分
	require.NoError(t, err)
	_, err = w.WriteString("OPQR")
	require.NoError(t, err)

	require.Equal(t, "0123456789abcdef", w.body.String(), "捕获内容应截断至上限")
}

// TestBodyCaptureWriter_WithinLimit 验证未超限时全量捕获。
func TestBodyCaptureWriter_WithinLimit(t *testing.T) {
	w := newTestBodyWriter(maxBodyCaptureBytes)

	payload := []byte(`{"code":500,"message":"service error"}`)
	_, err := w.Write(payload)
	require.NoError(t, err)

	require.Equal(t, string(payload), w.body.String())
}

// TestBodyCaptureWriter_Default 验证默认上限为 maxBodyCaptureBytes。
func TestBodyCaptureWriter_Default(t *testing.T) {
	w := newTestBodyWriter(0)
	require.Equal(t, maxBodyCaptureBytes, w.captureLimit(), "零值应使用默认上限")

	payload := make([]byte, maxBodyCaptureBytes+100)
	_, err := w.Write(payload)
	require.NoError(t, err)
	require.Equal(t, maxBodyCaptureBytes, w.body.Len(), "零值上限应截断至默认值")
}
