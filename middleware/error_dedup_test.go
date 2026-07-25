package middleware

import (
	"sync"
	"testing"
	"time"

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

// ---------- ExtractUserID ----------

func TestExtractUserID_FromContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(nil)
	c.Set(ContextKeyUserID, "u12345")

	uid := ExtractUserID(c)
	require.Equal(t, "u12345", uid)
}

func TestExtractUserID_Missing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(nil)

	uid := ExtractUserID(c)
	require.Empty(t, uid)
}

func TestExtractUserID_WrongType(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(nil)
	c.Set(ContextKeyUserID, 12345) // 错误类型

	uid := ExtractUserID(c)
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
