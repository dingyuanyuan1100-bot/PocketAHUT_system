package middleware

import (
	"fmt"
	"sync"
	"sync/atomic"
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
	cleanupInterval = time.Hour        // 清理协程执行间隔
)

// visitorEntry 限流器条目，附带最后访问时间用于过期清理。
type visitorEntry struct {
	limiter  *rate.Limiter
	lastSeen atomic.Int64 // UnixNano，避免每次读取加锁
}

// mustVisitorEntry 从 visitors 取出 *visitorEntry。
// 该 map 只由本包写入 *visitorEntry，类型不符即为不变量被破坏，属编程错误。
func mustVisitorEntry(v any) *visitorEntry {
	e, ok := v.(*visitorEntry)
	if !ok {
		panic(fmt.Sprintf("ratelimit: visitors 中出现非 *visitorEntry 值: %T", v))
	}
	return e
}

// mustVisitorIP 断言 visitors 的 key 为 string（只由本包写入）。
func mustVisitorIP(k any) string {
	ip, ok := k.(string)
	if !ok {
		panic(fmt.Sprintf("ratelimit: visitors 中出现非 string 键: %T", k))
	}
	return ip
}

// IPRateLimiter 基于 IP 的令牌桶限流器。
// 读热路径使用 sync.Map 零锁竞争，写路径（创建/驱逐）使用互斥锁。
type IPRateLimiter struct {
	visitors sync.Map // map[string]*visitorEntry
	count    atomic.Int64
	r        rate.Limit
	burst    int
	mu       sync.Mutex // 仅保护创建和驱逐
}

// NewIPRateLimiter 创建新的 IPRateLimiter 并启动后台清理协程。
func NewIPRateLimiter(r rate.Limit, burst int) *IPRateLimiter {
	rl := &IPRateLimiter{
		r:     r,
		burst: burst,
	}
	// 统一走 gopool 协程池，避免 raw goroutine 统一 panic 处理。
	gopool.Go(func() { rl.cleanup(cleanupInterval) })
	return rl
}

func (l *IPRateLimiter) getLimiter(ip string) *rate.Limiter {
	now := time.Now().UnixNano()

	// 快路径：已存在的 IP，无锁读取
	if v, ok := l.visitors.Load(ip); ok {
		e := mustVisitorEntry(v)
		e.lastSeen.Store(now)
		return e.limiter
	}

	// 慢路径：创建新条目
	return l.createLimiter(ip, now)
}

func (l *IPRateLimiter) createLimiter(ip string, now int64) *rate.Limiter {
	l.mu.Lock()
	defer l.mu.Unlock()

	// double-check（可能被其他 goroutine 抢先创建）
	if v, ok := l.visitors.Load(ip); ok {
		e := mustVisitorEntry(v)
		e.lastSeen.Store(now)
		return e.limiter
	}

	// 超过上限时驱逐最旧条目
	if l.count.Load() >= maxVisitors {
		l.evictOldest()
	}

	limiter := rate.NewLimiter(l.r, l.burst)
	e := &visitorEntry{limiter: limiter}
	e.lastSeen.Store(now)
	l.visitors.Store(ip, e)
	l.count.Add(1)
	return limiter
}

// evictOldest 驱逐 lastSeen 最旧的条目。调用方需持有 l.mu。
// 用 LoadAndDelete 而非 Delete：只有真正删除成功的调用方才能减计数，
// 否则与 cleanup/并发重建交叠时 count 会偏离真实条目数。
func (l *IPRateLimiter) evictOldest() {
	var oldestIP string
	var oldestTime int64

	l.visitors.Range(func(k, v any) bool {
		ip := mustVisitorIP(k)
		e := mustVisitorEntry(v)
		ts := e.lastSeen.Load()
		if oldestIP == "" || ts < oldestTime {
			oldestIP = ip
			oldestTime = ts
		}
		return true
	})

	if oldestIP == "" {
		return
	}
	if _, loaded := l.visitors.LoadAndDelete(oldestIP); loaded {
		l.count.Add(-1)
	}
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

// cleanup 定期清理闲置超过 visitorTTL 的 IP 条目。
// 与 createLimiter 可能并发（cleanup 不持 l.mu）：删除用 LoadAndDelete，
// 仅实际删到条目的调用方减计数，避免同一 IP 重建时计数多减而漂移。
func (l *IPRateLimiter) cleanup(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		l.sweepStale(time.Now().UnixNano())
	}
}

// sweepStale 清理 lastSeen 早于 now-visitorTTL 的条目并同步 count。
// 并发语义：可与 getLimiter/createLimiter 并发调用。
func (l *IPRateLimiter) sweepStale(now int64) {
	ttl := int64(visitorTTL)
	l.visitors.Range(func(k, v any) bool {
		e := mustVisitorEntry(v)
		if now-e.lastSeen.Load() <= ttl {
			return true
		}
		if _, loaded := l.visitors.LoadAndDelete(k); loaded {
			l.count.Add(-1)
		}
		return true
	})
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
		r:     r,
		burst: burst,
	}
}
