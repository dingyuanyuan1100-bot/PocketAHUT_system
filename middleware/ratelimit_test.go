package middleware

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"
)

func TestIPRateLimiterAllowHonorsBurstLimit(t *testing.T) {
	rl := newRateLimiterForTest(rate.Limit(1000), 2)

	require.True(t, rl.Allow("127.0.0.1"))
	require.True(t, rl.Allow("127.0.0.1"))
	require.False(t, rl.Allow("127.0.0.1"))
}

func TestIPRateLimiterReusesLimiterForSameIP(t *testing.T) {
	rl := newRateLimiterForTest(rate.Limit(1), 1)

	limiter1 := rl.getLimiter("127.0.0.1")
	limiter2 := rl.getLimiter("127.0.0.1")

	require.Same(t, limiter1, limiter2)
}

func TestIPRateLimiterEvictsWhenVisitorCountExceedsLimit(t *testing.T) {
	rl := &IPRateLimiter{
		r:     rate.Limit(1),
		burst: 1,
	}

	now := time.Now().UnixNano()
	for i := 0; i < maxVisitors; i++ {
		e := &visitorEntry{limiter: rate.NewLimiter(rate.Limit(1), 1)}
		e.lastSeen.Store(now)
		rl.visitors.Store(fmt.Sprintf("10.0.0.%d", i), e)
	}
	rl.count.Store(maxVisitors)

	_ = rl.getLimiter("10.0.1.1")
	require.Equal(t, int64(maxVisitors), rl.count.Load())
	_, ok := rl.visitors.Load("10.0.1.1")
	require.True(t, ok)
}

func TestIPRateLimiterMiddlewareRejectsExceededRequests(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rl := newRateLimiterForTest(rate.Limit(1000), 1)

	r := gin.New()
	r.Use(rl.Middleware())
	r.GET("/limited", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	req1 := httptest.NewRequest(http.MethodGet, "/limited", nil)
	req1.RemoteAddr = "127.0.0.1:12345"
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)
	require.Equal(t, http.StatusOK, w1.Code)
	require.Contains(t, w1.Body.String(), `"ok":true`)

	req2 := httptest.NewRequest(http.MethodGet, "/limited", nil)
	req2.RemoteAddr = "127.0.0.1:12345"
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	require.Equal(t, http.StatusTooManyRequests, w2.Code)

	var resp response.Response
	require.NoError(t, json.Unmarshal(w2.Body.Bytes(), &resp))
	require.Equal(t, http.StatusTooManyRequests, resp.Code)
	require.Equal(t, "请求过于频繁，请稍后再试", resp.Message)
}
