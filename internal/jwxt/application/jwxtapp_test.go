package application

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/shared/oplog"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/pkg/ttlcache"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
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

func newTokenTestService() (*Service, *fakeVpnSessionManager, *stubVpnAppAdapter) {
	fake := &fakeVpnSessionManager{}
	adapter := &stubVpnAppAdapter{
		tokenFn: func(_ context.Context, vpnUser, _ string) (string, error) {
			return "token-" + vpnUser, nil
		},
	}
	s := &Service{
		vpnSession:    fake,
		vpnAppAdapter: adapter,
		tokenCache:    ttlcache.New[string](jwxtAppTokenCacheMax),
	}
	return s, fake, adapter
}

// TestJwxtAppToken_CacheHit 验证首次登录后二次获取命中缓存，不重复登录。
func TestJwxtAppToken_CacheHit(t *testing.T) {
	svc, _, adapter := newTokenTestService()

	token1, err := svc.jwxtAppToken(context.Background(), "20260001", "20260001", "pwd")
	require.NoError(t, err)
	require.Equal(t, "token-20260001", token1)

	token2, err := svc.jwxtAppToken(context.Background(), "20260001", "20260001", "pwd")
	require.NoError(t, err)
	require.Equal(t, token1, token2)
	require.Equal(t, int64(1), adapter.loginCalls.Load(), "缓存命中不应重复登录")
}

// TestJwxtAppToken_ConcurrentSingleLogin 验证并发同 vpnUser 只触发一次登录（singleflight 合并）。
func TestJwxtAppToken_ConcurrentSingleLogin(t *testing.T) {
	svc, _, adapter := newTokenTestService()

	const workers = 16
	var wg sync.WaitGroup
	tokens := make([]string, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			t, err := svc.jwxtAppToken(context.Background(), "20260001", "20260001", "pwd")
			if err == nil {
				tokens[i] = t
			}
		}(i)
	}
	wg.Wait()

	for _, tk := range tokens {
		require.Equal(t, "token-20260001", tk, "所有并发调用应获得同一 token")
	}
	require.Equal(t, int64(1), adapter.loginCalls.Load(), "并发 miss 应只触发一次登录")
}

// TestJwxtAppToken_ExpiredRefreshed 验证缓存过期后重新登录。
func TestJwxtAppToken_ExpiredRefreshed(t *testing.T) {
	svc, _, adapter := newTokenTestService()

	_, err := svc.jwxtAppToken(context.Background(), "20260001", "20260001", "pwd")
	require.NoError(t, err)
	require.Equal(t, int64(1), adapter.loginCalls.Load())

	// 手动注入已过期条目（at 早于 now-TTL）
	svc.tokenCache.Set("20260001", "stale", time.Now().Add(-2*jwxtAppTokenTTL), jwxtAppTokenTTL)

	token, err := svc.jwxtAppToken(context.Background(), "20260001", "20260001", "pwd")
	require.NoError(t, err)
	require.Equal(t, "token-20260001", token, "过期缓存应触发重新登录")
	require.Equal(t, int64(2), adapter.loginCalls.Load())
}

// TestJwxtAppToken_CacheMaxEvicts 验证缓存超过上限时清理（过期优先，仍超则删最早）。
func TestJwxtAppToken_CacheMaxEvicts(t *testing.T) {
	svc, _, _ := newTokenTestService()

	// 塞入超过上限的条目（直接用过期时间极远的条目）
	for i := 0; i < jwxtAppTokenCacheMax+50; i++ {
		user := string(rune('A'+i%26)) + string(rune('a'+i%26)) + string(rune('0'+i%10)) + string(rune('0'+i/10%10))
		svc.tokenCache.Set(user, "t", time.Now().Add(time.Hour), jwxtAppTokenTTL)
	}

	// 触发一次写入，应触发清理并收缩
	_, err := svc.jwxtAppToken(context.Background(), "20260001", "20260001", "pwd")
	require.NoError(t, err)

	size := svc.tokenCache.Len()
	require.LessOrEqual(t, size, jwxtAppTokenCacheMax, "缓存条目数不应超过上限")
}

// TestJwxtAppToken_DifferentUsersIsolated 验证不同 vpnUser 缓存隔离。
func TestJwxtAppToken_DifferentUsersIsolated(t *testing.T) {
	svc, _, adapter := newTokenTestService()

	t1, err := svc.jwxtAppToken(context.Background(), "userA", "userA", "pwd")
	require.NoError(t, err)
	t2, err := svc.jwxtAppToken(context.Background(), "userB", "userB", "pwd")
	require.NoError(t, err)

	require.NotEqual(t, t1, t2)
	require.Equal(t, int64(2), adapter.loginCalls.Load())
}

// newJwxtAppService 构造带 VPN 绑定与 jwxtapp 通道的 Service。
func newJwxtAppService(t *testing.T, vpn *stubVpnSessionManager, adapter *stubVpnAppAdapter) *Service {
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.VpnCasSysCode,
		Username: "vpn1", Password: encryptPwd(t, "vpnpass"),
	})
	return NewService(&stubJwxtGateway{}, vpn, nil, adapter, credential.NewResolver(repo), newStubSysCredRepo(), &stubJwxtCache{}, false, oplog.NewRecorder())
}

// TestQueryJwxtAppGrade 学期成绩 JSON 直取。
func TestQueryJwxtAppGrade(t *testing.T) {
	body := `{"code":"1","Msg":"success","data":[{"studentID":"20260001","name":"张三","achievement":[{"courseName":"高等数学","fraction":"92","credit":4}]}]}`
	vpn := &stubVpnSessionManager{}
	adapter := &stubVpnAppAdapter{body: []byte(body)}
	svc := newJwxtAppService(t, vpn, adapter)

	result, err := svc.QueryJwxtAppGrade(testCtx(appJwxtCreds()), "u1", "2026-2027-1")
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, "20260001", result.StudentID)
	require.Len(t, result.Achievement, 1)
	require.Equal(t, "高等数学", result.Achievement[0].CourseName)
	require.Equal(t, "92", string(result.Achievement[0].Fraction), "JSON 数字/字符串应统一解析为 FlexString")
}

// TestQueryJwxtAppGrade_Empty 无成绩数据返回 nil,nil。
func TestQueryJwxtAppGrade_Empty(t *testing.T) {
	body := `{"code":"1","Msg":"success","data":[]}`
	vpn := &stubVpnSessionManager{}
	adapter := &stubVpnAppAdapter{body: []byte(body)}
	svc := newJwxtAppService(t, vpn, adapter)

	result, err := svc.QueryJwxtAppGrade(testCtx(appJwxtCreds()), "u1", "2026-2027-1")
	require.NoError(t, err)
	require.Nil(t, result)
}

// TestQueryJwxtAppGrade_UpstreamCode 上游返回非 1 码报错。
func TestQueryJwxtAppGrade_UpstreamCode(t *testing.T) {
	body := `{"code":"500","Msg":"server error","data":""}`
	vpn := &stubVpnSessionManager{}
	adapter := &stubVpnAppAdapter{body: []byte(body)}
	svc := newJwxtAppService(t, vpn, adapter)

	_, err := svc.QueryJwxtAppGrade(testCtx(appJwxtCreds()), "u1", "2026-2027-1")
	require.Error(t, err)
}

// TestQueryJwxtAppGrade_NotEnabled vpnSession 为 nil（直连模式）时 jwxtapp 通道报错。
func TestQueryJwxtAppGrade_NotEnabled(t *testing.T) {
	svc := newDirectService(&stubJwxtGateway{}, newStubExtUserRepo(), newStubSysCredRepo(), &stubJwxtCache{})
	_, err := svc.QueryJwxtAppGrade(testCtx(appJwxtCreds()), "u1", "2026-2027-1")
	require.Error(t, err)
}

// TestQueryJwxtAppSchedule 课表课程列表 JSON 直取。
func TestQueryJwxtAppSchedule(t *testing.T) {
	body := `{"code":"1","Msg":"success","data":[{"courseName":"数据结构"}]}`
	vpn := &stubVpnSessionManager{}
	adapter := &stubVpnAppAdapter{body: []byte(body)}
	svc := newJwxtAppService(t, vpn, adapter)

	courses, err := svc.QueryJwxtAppSchedule(testCtx(appJwxtCreds()), "u1", "2026-2027-1")
	require.NoError(t, err)
	require.Len(t, courses, 1)
	require.Equal(t, "数据结构", courses[0].CourseName)
}

// TestFlexStringUnmarshal 兼容 JSON 数字/字符串。
func TestFlexStringUnmarshal(t *testing.T) {
	var f FlexString
	require.NoError(t, f.UnmarshalJSON([]byte(`"4.5"`)))
	require.Equal(t, FlexString("4.5"), f)
	require.NoError(t, f.UnmarshalJSON([]byte(`4.5`)))
	require.Equal(t, FlexString("4.5"), f)
	require.NoError(t, f.UnmarshalJSON([]byte(`1`)))
	require.Equal(t, FlexString("1"), f)
}
