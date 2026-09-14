package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// clientIPServed 让请求穿过引擎，返回 handler 中观察到的 ClientIP。
func clientIPServed(t *testing.T, engine *gin.Engine, remoteAddr, forwardedFor string) string {
	t.Helper()
	var seen string
	engine.GET("/probe", func(c *gin.Context) { seen = c.ClientIP() })

	req := httptest.NewRequest(http.MethodGet, "/probe", nil)
	req.RemoteAddr = remoteAddr
	if forwardedFor != "" {
		req.Header.Set("X-Forwarded-For", forwardedFor)
	}
	engine.ServeHTTP(httptest.NewRecorder(), req)
	return seen
}

// TestConfigureTrustedProxiesIgnoresForwardedHeaderByDefault 未配置代理时不得采信 X-Forwarded-For。
// 回归：gin 默认信任全部代理，ClientIP 取客户端自填的 XFF → per-IP 限流可被绕过。
func TestConfigureTrustedProxiesIgnoresForwardedHeaderByDefault(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	require.NoError(t, ConfigureTrustedProxies(engine, nil))

	got := clientIPServed(t, engine, "203.0.113.7:5555", "1.2.3.4")

	require.Equal(t, "203.0.113.7", got, "应使用 TCP 对端地址，而非伪造的 XFF")
}

// TestConfigureTrustedProxiesHonorsForwardedHeaderFromTrustedProxy 来自可信代理的 XFF 应被采信。
func TestConfigureTrustedProxiesHonorsForwardedHeaderFromTrustedProxy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	require.NoError(t, ConfigureTrustedProxies(engine, []string{"127.0.0.0/8"}))

	got := clientIPServed(t, engine, "127.0.0.1:5555", "1.2.3.4")

	require.Equal(t, "1.2.3.4", got, "可信代理转发时应用 XFF 还原真实客户端")
}

// TestConfigureTrustedProxiesRejectsUntrustedForwardedHeader 非可信来源的 XFF 仍被忽略。
func TestConfigureTrustedProxiesRejectsUntrustedForwardedHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	require.NoError(t, ConfigureTrustedProxies(engine, []string{"10.0.0.0/8"}))

	got := clientIPServed(t, engine, "203.0.113.7:5555", "1.2.3.4")

	require.Equal(t, "203.0.113.7", got)
}

// TestConfigureTrustedProxiesRejectsInvalidCIDR 非法 CIDR 直接报错，不得静默降级为全信任。
func TestConfigureTrustedProxiesRejectsInvalidCIDR(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()

	require.Error(t, ConfigureTrustedProxies(engine, []string{"not-a-cidr"}))
}

// TestRateLimiterSharesBucketWhenForwardedHeaderSpoofed 伪造 XFF 不能绕过限流（端到端回归）。
func TestRateLimiterSharesBucketWhenForwardedHeaderSpoofed(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	require.NoError(t, ConfigureTrustedProxies(engine, nil))

	rl := newRateLimiterForTest(1, 2)
	engine.Use(rl.Middleware())
	engine.GET("/limited", func(c *gin.Context) { c.Status(http.StatusOK) })

	rejected := 0
	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodGet, "/limited", nil)
		req.RemoteAddr = "203.0.113.7:5555"
		req.Header.Set("X-Forwarded-For", "10.0.0."+string(rune('1'+i)))
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		if rec.Code == http.StatusTooManyRequests {
			rejected++
		}
	}

	require.Positive(t, rejected, "伪造 XFF 不应获得新的令牌桶")
}
