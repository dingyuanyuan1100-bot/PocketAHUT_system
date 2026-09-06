package middleware

import (
	"sync"
	"time"

	"github.com/domye/campus/config"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/gopool"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// maxVisitors 每个限流器最多跟踪的 IP 数量，防止恶意 IP 池耗尽内存
const (
	maxVisitors     = 10000
	visitorTTL      = 30 * time.Minute // 闲置超过此时间的条目被清理
)

// visitorEntry 限流器条目，附带最后访问时间用于过期清理。
type visitorEntry struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// IPRateLimiter 基于 IP 的令牌桶限流器（对并发安全）。
type IPRateLimiter struct {
	mu       sync.RWMutex
	visitors map[string]*visitorEntry
	r        rate.Limit
	burst    int
}

// NewIPRateLimiter 创建新的 IPRateLimiter 并启动后台清理协程。
func NewIPRateLimiter(r rate.Limit, burst int) *IPRateLimiter {
	rl := &IPRateLimiter{
		visitors: make(map[string]*visitorEntry),
		r:        r,
		burst:    burst,
	}
	// 统一走 gopool 协程池，避免 raw goroutine 绕过统一 panic 处理。
	gopool.Go(func() { rl.cleanup(time.Hour) })
	return rl
}

func (l *IPRateLimiter) getLimiter(ip string) *rate.Limiter {
	now := time.Now()

	l.mu.RLock()
	e, exists := l.visitors[ip]
	l.mu.RUnlock()
	if exists {
		e.lastSeen = now
		return e.limiter
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	// double-check
	if e, exists = l.visitors[ip]; exists {
		e.lastSeen = now
		return e.limiter
	}
	// 超过上限时驱逐最旧条目
	if len(l.visitors) >= maxVisitors {
		var oldestIP string
		var oldestTime time.Time
		for k, v := range l.visitors {
			if oldestIP == "" || v.lastSeen.Before(oldestTime) {
				oldestIP = k
				oldestTime = v.lastSeen
			}
		}
		delete(l.visitors, oldestIP)
	}
	limiter := rate.NewLimiter(l.r, l.burst)
	l.visitors[ip] = &visitorEntry{limiter: limiter, lastSeen: now}
	return limiter
}

func (l *IPRateLimiter) Allow(ip string) bool {
	return l.getLimiter(ip).Allow()
}

// Middleware 返回 Gin 中间件处理器
func (l *IPRateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !l.Allow(c.ClientIP()) {
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeRateLimited, "请求过于频繁，请稍后再试"))
			c.Abort()
			return
		}
		c.Next()
	}
}

// cleanup 定期清理闲置超过 visitorTTL 的 IP 条目
func (l *IPRateLimiter) cleanup(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		l.mu.Lock()
		now := time.Now()
		for ip, e := range l.visitors {
			if now.Sub(e.lastSeen) > visitorTTL {
				delete(l.visitors, ip)
			}
		}
		l.mu.Unlock()
	}
}

// ==================== 工厂函数（参考 new-api 的 rateLimitFactory 模式） ====================

// 三个分类限流器实例，延迟初始化，各自独立配置。
var (
	authOnce   sync.Once
	apiOnce    sync.Once
	publicOnce sync.Once

	authLimiter   *IPRateLimiter
	apiLimiter    *IPRateLimiter
	publicLimiter *IPRateLimiter
)

// AuthRateLimit 认证接口限流中间件（登录/注册等敏感操作）。
//
// 配置键：rate_limit.auth.rate / rate_limit.auth.burst
// 默认值：5 req/s, burst 10
func AuthRateLimit() gin.HandlerFunc {
	authOnce.Do(func() {
		rlc := config.GetConfig().RateLimit
		authLimiter = NewIPRateLimiter(rate.Limit(rlc.Auth.Rate), rlc.Auth.Burst)
	})
	return authLimiter.Middleware()
}

// APIRateLimit 一般 API 限流中间件（课表/电费/洗衣机等查询）。
//
// 配置键：rate_limit.api.rate / rate_limit.api.burst
// 默认值：30 req/s, burst 60
func APIRateLimit() gin.HandlerFunc {
	apiOnce.Do(func() {
		rlc := config.GetConfig().RateLimit
		apiLimiter = NewIPRateLimiter(rate.Limit(rlc.API.Rate), rlc.API.Burst)
	})
	return apiLimiter.Middleware()
}

// PublicRateLimit 公开接口限流中间件（楼栋列表等无需认证的查询）。
//
// 配置键：rate_limit.public.rate / rate_limit.public.burst
// 默认值：20 req/s, burst 40
func PublicRateLimit() gin.HandlerFunc {
	publicOnce.Do(func() {
		rlc := config.GetConfig().RateLimit
		publicLimiter = NewIPRateLimiter(rate.Limit(rlc.Public.Rate), rlc.Public.Burst)
	})
	return publicLimiter.Middleware()
}

// ==================== 测试辅助 ====================

// newRateLimiterForTest 创建不带后台清理协程的限流器（仅供测试使用）。
func newRateLimiterForTest(r rate.Limit, burst int) *IPRateLimiter {
	return &IPRateLimiter{
		visitors: make(map[string]*visitorEntry),
		r:        r,
		burst:    burst,
	}
}
