package application

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/stretchr/testify/require"
)

// fakeVpnSessionManager 测试用 VPN 会话管理器：只实现 LoginJwxtApp，统计调用次数。
type fakeVpnSessionManager struct {
	vpncasApp.VpnSessionManager // 嵌入接口，未实现方法不会被测试调用
	loginCalls                  atomic.Int64
}

func (f *fakeVpnSessionManager) LoginJwxtApp(ctx context.Context, vpnUser, vpnPass string) (string, error) {
	f.loginCalls.Add(1)
	return "token-" + vpnUser, nil
}

func newTokenTestService() (*Service, *fakeVpnSessionManager) {
	fake := &fakeVpnSessionManager{}
	s := &Service{
		vpnCasService: fake,
		tokenCache:    make(map[string]cachedJwxtAppToken),
	}
	return s, fake
}

// TestJwxtAppToken_CacheHit 验证首次登录后二次获取命中缓存，不重复登录。
func TestJwxtAppToken_CacheHit(t *testing.T) {
	svc, fake := newTokenTestService()

	token1, err := svc.jwxtAppToken(context.Background(), "20260001", "pwd")
	require.NoError(t, err)
	require.Equal(t, "token-20260001", token1)

	token2, err := svc.jwxtAppToken(context.Background(), "20260001", "pwd")
	require.NoError(t, err)
	require.Equal(t, token1, token2)
	require.Equal(t, int64(1), fake.loginCalls.Load(), "缓存命中不应重复登录")
}

// TestJwxtAppToken_ConcurrentSingleLogin 验证并发同 vpnUser 只触发一次登录（singleflight 合并）。
func TestJwxtAppToken_ConcurrentSingleLogin(t *testing.T) {
	svc, fake := newTokenTestService()

	const workers = 16
	var wg sync.WaitGroup
	tokens := make([]string, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			t, err := svc.jwxtAppToken(context.Background(), "20260001", "pwd")
			if err == nil {
				tokens[i] = t
			}
		}(i)
	}
	wg.Wait()

	for _, tk := range tokens {
		require.Equal(t, "token-20260001", tk, "所有并发调用应获得同一 token")
	}
	require.Equal(t, int64(1), fake.loginCalls.Load(), "并发 miss 应只触发一次登录")
}

// TestJwxtAppToken_ExpiredRefreshed 验证缓存过期后重新登录。
func TestJwxtAppToken_ExpiredRefreshed(t *testing.T) {
	svc, fake := newTokenTestService()

	_, err := svc.jwxtAppToken(context.Background(), "20260001", "pwd")
	require.NoError(t, err)
	require.Equal(t, int64(1), fake.loginCalls.Load())

	// 手动注入已过期条目
	svc.tokenCacheMu.Lock()
	svc.tokenCache["20260001"] = cachedJwxtAppToken{token: "stale", expiredAt: time.Now().Add(-time.Second)}
	svc.tokenCacheMu.Unlock()

	token, err := svc.jwxtAppToken(context.Background(), "20260001", "pwd")
	require.NoError(t, err)
	require.Equal(t, "token-20260001", token, "过期缓存应触发重新登录")
	require.Equal(t, int64(2), fake.loginCalls.Load())
}

// TestJwxtAppToken_CacheMaxEvicts 验证缓存超过上限时清理（过期优先，仍超则删最早）。
func TestJwxtAppToken_CacheMaxEvicts(t *testing.T) {
	svc, fake := newTokenTestService()

	// 塞入超过上限的条目（直接用过期时间极远的条目）
	for i := 0; i < jwxtAppTokenCacheMax+50; i++ {
		user := string(rune('A' + i%26)) + string(rune('a'+i%26)) + string(rune('0'+i%10)) + string(rune('0'+i/10%10))
		svc.tokenCacheMu.Lock()
		svc.tokenCache[user] = cachedJwxtAppToken{token: "t", expiredAt: time.Now().Add(time.Hour)}
		svc.tokenCacheMu.Unlock()
	}

	// 触发一次写入，应触发清理并收缩
	_, err := svc.jwxtAppToken(context.Background(), "20260001", "pwd")
	require.NoError(t, err)

	svc.tokenCacheMu.Lock()
	size := len(svc.tokenCache)
	svc.tokenCacheMu.Unlock()
	require.LessOrEqual(t, size, jwxtAppTokenCacheMax, "缓存条目数不应超过上限")
	_ = fake
}

// TestJwxtAppToken_DifferentUsersIsolated 验证不同 vpnUser 缓存隔离。
func TestJwxtAppToken_DifferentUsersIsolated(t *testing.T) {
	svc, fake := newTokenTestService()

	t1, err := svc.jwxtAppToken(context.Background(), "userA", "pwd")
	require.NoError(t, err)
	t2, err := svc.jwxtAppToken(context.Background(), "userB", "pwd")
	require.NoError(t, err)

	require.NotEqual(t, t1, t2)
	require.Equal(t, int64(2), fake.loginCalls.Load())
}
