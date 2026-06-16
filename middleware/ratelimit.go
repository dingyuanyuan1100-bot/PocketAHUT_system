package middleware

import (
	"sync"
	"time"

	"github.com/domye/campus/common"
	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// maxVisitors 每个限流器最多跟踪的 IP 数量，防止恶意 IP 池耗尽内存
const maxVisitors = 10000

// IPRateLimiter 基于 IP 的令牌桶限流器
type IPRateLimiter struct {
	mu       sync.RWMutex
	visitors map[string]*rate.Limiter
	r        rate.Limit
	burst    int
}

func newIPRateLimiter(r rate.Limit, burst int) *IPRateLimiter {
	rl := &IPRateLimiter{
		visitors: make(map[string]*rate.Limiter),
		r:        r,
		burst:    burst,
	}
	go rl.cleanup(time.Hour)
	return rl
}

func (l *IPRateLimiter) getLimiter(ip string) *rate.Limiter {
	l.mu.RLock()
	limiter, exists := l.visitors[ip]
	l.mu.RUnlock()
	if exists {
		return limiter
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	// double-check
	if limiter, exists = l.visitors[ip]; exists {
		return limiter
	}
	// 超过上限时驱逐一个旧条目，防止恶意 IP 耗尽内存
	if len(l.visitors) >= maxVisitors {
		for k := range l.visitors {
			delete(l.visitors, k)
			break
		}
	}
	limiter = rate.NewLimiter(l.r, l.burst)
	l.visitors[ip] = limiter
	return limiter
}

func (l *IPRateLimiter) Allow(ip string) bool {
	return l.getLimiter(ip).Allow()
}

// cleanup 定期清理闲置超过 30 分钟的 IP 条目
func (l *IPRateLimiter) cleanup(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		l.mu.Lock()
		for ip, lim := range l.visitors {
			// 如果令牌桶已满（未被使用一段时间），删除该条目
			if lim.Tokens() >= float64(l.burst) {
				delete(l.visitors, ip)
			}
		}
		l.mu.Unlock()
	}
}

// Middleware 返回 Gin 中间件
func (l *IPRateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !l.Allow(c.ClientIP()) {
			common.Fail(c, 429, "请求过于频繁，请稍后再试")
			c.Abort()
			return
		}
		c.Next()
	}
}

// 预定义的限流器实例
var (
	// AuthRateLimiter 认证接口限流器（登录/注册等敏感操作）
	// 5 req/s, burst 10
	AuthRateLimiter = newIPRateLimiter(5, 10)

	// APIRateLimiter 一般 API 限流器（课表/电费/洗衣机等查询）
	// 30 req/s, burst 60
	APIRateLimiter = newIPRateLimiter(30, 60)

	// PublicRateLimiter 公开接口限流器（楼栋列表等）
	// 20 req/s, burst 40
	PublicRateLimiter = newIPRateLimiter(20, 40)
)
