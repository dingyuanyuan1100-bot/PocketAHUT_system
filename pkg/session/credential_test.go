package session

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newMemManager 内存凭证管理器替身（map 模拟 token 存储）。
func newMemManager() *CredentialManager {
	var (
		mu    sync.Mutex
		creds = map[string]string{}
	)
	return NewCredentialManager(
		"test",
		func(ctx context.Context, key string) (string, bool, error) {
			mu.Lock()
			defer mu.Unlock()
			token, ok := creds[key]
			return token, ok, nil
		},
		func(ctx context.Context, key, token string) error {
			mu.Lock()
			defer mu.Unlock()
			creds[key] = token
			return nil
		},
	)
}

// countingLogin 返回带调用计数的登录函数。
func countingLogin(count *atomic.Int64) func(context.Context) (*CachedCredential, error) {
	return func(ctx context.Context) (*CachedCredential, error) {
		count.Add(1)
		return &CachedCredential{Cookies: map[string]string{"SID": "new-session"}}, nil
	}
}

// TestEnsureCacheHit 缓存命中时不触发登录。
func TestEnsureCacheHit(t *testing.T) {
	mgr := newMemManager()
	require.NoError(t, mgr.Save(context.Background(), "k", &CachedCredential{Cookies: map[string]string{"SID": "cached"}}))
	var login atomic.Int64

	cred, err := mgr.Ensure(context.Background(), "k", false, countingLogin(&login))

	require.NoError(t, err)
	require.NotNil(t, cred)
	assert.Equal(t, "cached", cred.Cookies["SID"])
	assert.Equal(t, int64(0), login.Load())
}

// TestEnsureCacheGuardRejectsCachedCredential 缓存存在但 authority 已失效时不得返回旧凭证。
func TestEnsureCacheGuardRejectsCachedCredential(t *testing.T) {
	mgr := newMemManager()
	require.NoError(t, mgr.Save(context.Background(), "k", &CachedCredential{Cookies: map[string]string{"SID": "cached"}}))
	guardErr := errors.New("binding removed")
	var login atomic.Int64

	cred, err := mgr.EnsureWithCacheGuard(context.Background(), "k", false, func(context.Context) error {
		return guardErr
	}, countingLogin(&login))

	require.ErrorIs(t, err, guardErr)
	assert.Nil(t, cred)
	assert.Equal(t, int64(0), login.Load(), "guard 失败时不得退回登录并掩盖解绑状态")
}

// TestEnsureCacheGuardSkipsOnMiss cache miss 已由 loginFn 校验 authority，不重复执行 guard。
func TestEnsureCacheGuardSkipsOnMiss(t *testing.T) {
	mgr := newMemManager()
	var login atomic.Int64
	var guard atomic.Int64

	cred, err := mgr.EnsureWithCacheGuard(context.Background(), "k", false, func(context.Context) error {
		guard.Add(1)
		return nil
	}, countingLogin(&login))

	require.NoError(t, err)
	require.NotNil(t, cred)
	assert.Equal(t, int64(0), guard.Load())
	assert.Equal(t, int64(1), login.Load())
}

// TestEnsureConcurrentLogin 缓存缺失时并发调用只触发一次登录（singleflight 合并）。
func TestEnsureConcurrentLogin(t *testing.T) {
	mgr := newMemManager()
	var login atomic.Int64

	const n = 20
	var wg sync.WaitGroup
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = mgr.Ensure(context.Background(), "k", false, countingLogin(&login))
		}(i)
	}
	wg.Wait()

	for _, err := range errs {
		require.NoError(t, err)
	}
	assert.Equal(t, int64(1), login.Load(), "并发合并后应只登录一次")
}

// TestEnsureConcurrentCallersGetPrivateCookies 并发等待者不得共享同一个 Cookies map。
// 回归：singleflight 把同一个 *CachedCredential 交给所有等待者，而调用方会就地写入
// Cookies（如 jwxt 更新 sessionID），共享即 concurrent map write → 进程 fatal。
func TestEnsureConcurrentCallersGetPrivateCookies(t *testing.T) {
	mgr := newMemManager()
	// 登录函数刻意放慢，让全部并发调用者都落进同一个 singleflight 窗口。
	login := func(ctx context.Context) (*CachedCredential, error) {
		time.Sleep(50 * time.Millisecond)
		return &CachedCredential{Cookies: map[string]string{"SID": "shared"}}, nil
	}

	const n = 20
	creds := make([]*CachedCredential, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			creds[i], _ = mgr.Ensure(context.Background(), "k", false, login)
		}(i)
	}
	wg.Wait()

	for i, cred := range creds {
		require.NotNil(t, cred, "第 %d 个调用者应拿到凭证", i)
	}
	// 一个调用者就地写入不得影响其他调用者。
	creds[0].Cookies["updated-session"] = "x"
	for i := 1; i < n; i++ {
		assert.NotContains(t, creds[i].Cookies, "updated-session",
			"第 %d 个调用者与第 0 个共享了 Cookies map", i)
	}
}

// TestEnsureForceRelogin force=true 跳过缓存强制登录并回写。
func TestEnsureForceRelogin(t *testing.T) {
	mgr := newMemManager()
	require.NoError(t, mgr.Save(context.Background(), "k", &CachedCredential{Cookies: map[string]string{"SID": "cached"}}))
	var login atomic.Int64

	cred, err := mgr.Ensure(context.Background(), "k", true, countingLogin(&login))

	require.NoError(t, err)
	require.NotNil(t, cred)
	assert.Equal(t, "new-session", cred.Cookies["SID"])
	assert.Equal(t, int64(1), login.Load())
}

// TestEnsureLoginError 登录失败时返回错误且不回写缓存。
func TestEnsureLoginError(t *testing.T) {
	mgr := newMemManager()
	loginErr := errors.New("上游登录失败")

	cred, err := mgr.Ensure(context.Background(), "k", false, func(ctx context.Context) (*CachedCredential, error) {
		return nil, loginErr
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, loginErr)
	assert.Nil(t, cred)
}

// TestEnsurePropagatesStorageReadError 仓储读失败必须上抛，不得当作 cache miss 触发上游登录。
// 回归：Redis 故障时每个请求都会去上游登录（可触发风控）。
func TestEnsurePropagatesStorageReadError(t *testing.T) {
	storageErr := errors.New("redis unreachable")
	mgr := NewCredentialManager("test",
		func(ctx context.Context, key string) (string, bool, error) {
			return "", false, storageErr
		},
		func(ctx context.Context, key, token string) error { return nil },
	)
	var login atomic.Int64

	cred, err := mgr.Ensure(context.Background(), "k", false, countingLogin(&login))

	require.ErrorIs(t, err, storageErr)
	assert.Nil(t, cred)
	assert.Equal(t, int64(0), login.Load(), "存储读失败不得降级为登录")
}

// TestEnsureTreatsUnparsableCacheAsMiss 缓存内容不可解析（脏数据）时仍走登录重建，不硬失败。
func TestEnsureTreatsUnparsableCacheAsMiss(t *testing.T) {
	mgr := NewCredentialManager("test",
		func(ctx context.Context, key string) (string, bool, error) {
			return "not-json", true, nil
		},
		func(ctx context.Context, key, token string) error { return nil },
	)
	var login atomic.Int64

	cred, err := mgr.Ensure(context.Background(), "k", false, countingLogin(&login))

	require.NoError(t, err)
	require.NotNil(t, cred)
	assert.Equal(t, int64(1), login.Load(), "脏缓存应触发重登录自愈")
}

// TestNewSysCredentialManager 基于 token 仓储的构造：found=false（无凭证）时触发登录。
func TestNewSysCredentialManager(t *testing.T) {
	var (
		mu    sync.Mutex
		token string
	)
	repo := &sysTokenRepo{
		get: func(ctx context.Context, key, sysCode string) (string, bool, error) {
			mu.Lock()
			defer mu.Unlock()
			return token, token != "", nil
		},
		set: func(ctx context.Context, key, sysCode, v string) error {
			mu.Lock()
			defer mu.Unlock()
			token = v
			return nil
		},
	}
	mgr := NewSysCredentialManager("sys", repo)
	var login atomic.Int64

	cred, err := mgr.Ensure(context.Background(), "u1", false, countingLogin(&login))

	require.NoError(t, err)
	require.NotNil(t, cred)
	assert.Equal(t, "new-session", cred.Cookies["SID"])
	assert.Equal(t, int64(1), login.Load())
}

// sysTokenRepo 测试用 token 仓储替身。
type sysTokenRepo struct {
	get func(ctx context.Context, key, sysCode string) (string, bool, error)
	set func(ctx context.Context, key, sysCode, token string) error
}

func (r *sysTokenRepo) Get(ctx context.Context, key, sysCode string) (string, bool, error) {
	return r.get(ctx, key, sysCode)
}
func (r *sysTokenRepo) Set(ctx context.Context, key, sysCode, token string) error {
	return r.set(ctx, key, sysCode, token)
}

// TestEnsureNamespaceIsolation 不同命名空间的管理器互不干扰（学号跨系统冲突场景）。
func TestEnsureNamespaceIsolation(t *testing.T) {
	chaoxing := newMemManager()
	jwxt := newMemManager()
	require.NoError(t, chaoxing.Save(context.Background(), "20260001", &CachedCredential{Cookies: map[string]string{"SID": "cx"}}))

	// jwxt 同 key 缓存缺失 → 登录
	cred, err := jwxt.Ensure(context.Background(), "20260001", false, countingLogin(new(atomic.Int64)))
	require.NoError(t, err)
	assert.Equal(t, "new-session", cred.Cookies["SID"])

	// chaoxing 缓存不受影响
	cached, err := chaoxing.Ensure(context.Background(), "20260001", false, func(ctx context.Context) (*CachedCredential, error) {
		t.Fatal("不应触发登录")
		return nil, nil
	})
	require.NoError(t, err)
	assert.Equal(t, "cx", cached.Cookies["SID"])
}
