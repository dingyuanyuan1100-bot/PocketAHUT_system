package application

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/vpncas/cas"
	wiseDomain "github.com/domye/campus/internal/wise/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/dbutil"
	"github.com/domye/campus/pkg/operationoutcome"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
	wiseCache "github.com/domye/campus/storage/redis/wise"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var wiseTestCreds = credential.SystemCredsMap{"vpncas": {Account: "vpn_u", Password: "vpn_p"}}

func ctxWithCreds() context.Context {
	return credential.WithSystemCredsMap(context.Background(), wiseTestCreds)
}

// TestMain 初始化配置：解密/加密子系统密码依赖 config.GetConfig()，未初始化会失败。
func TestMain(m *testing.M) {
	config.SetForTesting(config.Config{
		Database: config.DatabaseConfig{SysPasswordEncryptKey: "test-wise-key"},
	})
	m.Run()
}

// ---------- 测试替身 ----------

type stubWiseGateway struct {
	loginFunc            func(ctx context.Context, portalURL, token string) (*wiseDomain.Session, error)
	scanPosFunc          func(ctx context.Context, portalURL string, cookies map[string]string) (*wiseDomain.ScanPosResponse, error)
	getQuoteFunc         func(ctx context.Context, siteID, posMode, num int, cookies map[string]string) (*wiseDomain.QuoteResponse, error)
	selectPurseFunc      func(ctx context.Context, siteID, purseNum int, cookies map[string]string) (*wiseDomain.PurseInfo, error)
	startOrderFunc       func(ctx context.Context, req *wiseDomain.StartOrderRequest, cookies map[string]string) (*wiseDomain.StartOrderResponse, error)
	cmdCtrlOrderPortFunc func(ctx context.Context, req *wiseDomain.CmdCtrlOrderPortRequest, cookies map[string]string) error
	queryOrderListFunc   func(ctx context.Context, cookies map[string]string) ([]wiseDomain.OrderListResponse, error)
}

func (g *stubWiseGateway) Login(ctx context.Context, portalURL, token string) (*wiseDomain.Session, error) {
	return g.loginFunc(ctx, portalURL, token)
}
func (g *stubWiseGateway) ScanPos(ctx context.Context, portalURL string, cookies map[string]string) (*wiseDomain.ScanPosResponse, error) {
	return g.scanPosFunc(ctx, portalURL, cookies)
}
func (g *stubWiseGateway) GetQuote(ctx context.Context, siteID, posMode, num int, cookies map[string]string) (*wiseDomain.QuoteResponse, error) {
	return g.getQuoteFunc(ctx, siteID, posMode, num, cookies)
}
func (g *stubWiseGateway) SelectPurse(ctx context.Context, siteID, purseNum int, cookies map[string]string) (*wiseDomain.PurseInfo, error) {
	return g.selectPurseFunc(ctx, siteID, purseNum, cookies)
}
func (g *stubWiseGateway) StartOrder(ctx context.Context, req *wiseDomain.StartOrderRequest, cookies map[string]string) (*wiseDomain.StartOrderResponse, error) {
	return g.startOrderFunc(ctx, req, cookies)
}
func (g *stubWiseGateway) CmdCtrlOrderPort(ctx context.Context, req *wiseDomain.CmdCtrlOrderPortRequest, cookies map[string]string) error {
	return g.cmdCtrlOrderPortFunc(ctx, req, cookies)
}
func (g *stubWiseGateway) QueryOrderList(ctx context.Context, cookies map[string]string) ([]wiseDomain.OrderListResponse, error) {
	return g.queryOrderListFunc(ctx, cookies)
}

var _ WiseGateway = (*stubWiseGateway)(nil)

// stubCASLoginer CAS 登录替身。
type stubCASLoginer struct {
	loginFunc func(ctx context.Context, username, password, serviceURL string) (string, error)
}

func (c *stubCASLoginer) LoginByCAS(ctx context.Context, username, password, serviceURL string) (string, error) {
	return c.loginFunc(ctx, username, password, serviceURL)
}

var _ cas.CASLoginer = (*stubCASLoginer)(nil)

// stubExtUserRepo 外部系统用户仓库替身，仅使用 GetSysUserByUserID。
type stubExtUserRepo struct {
	user *extSysUserDB.SysUser
	err  error
}

func (r *stubExtUserRepo) GetSysUserByUserID(context.Context, string, string) (*extSysUserDB.SysUser, error) {
	return r.user, r.err
}
func (r *stubExtUserRepo) DeleteSysUser(context.Context, string, string) error { return nil }
func (r *stubExtUserRepo) ListSysUsersByUserID(context.Context, string) ([]extSysUserDB.SysUser, error) {
	return nil, nil
}
func (r *stubExtUserRepo) UpsertSysUser(context.Context, string, string, string, string) error {
	return nil
}
func (r *stubExtUserRepo) GetSysUserByUsername(context.Context, string, string) (*extSysUserDB.SysUser, error) {
	return nil, nil
}
func (r *stubExtUserRepo) UpdateVpnEnabled(context.Context, string, string, *bool) error { return nil }

var _ extSysUserDB.ExtUserRepoInterface = (*stubExtUserRepo)(nil)

// stubSysCredRepo 凭证缓存仓库替身。
type stubSysCredRepo struct {
	mu     sync.Mutex
	store  map[string]*extSysUserCache.SysCredential
	getErr error
	setErr error
}

func newStubSysCredRepo() *stubSysCredRepo {
	return &stubSysCredRepo{store: make(map[string]*extSysUserCache.SysCredential)}
}

func (s *stubSysCredRepo) Get(_ context.Context, userID, sysCode string) (*extSysUserCache.SysCredential, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store[userID+"|"+sysCode], nil
}
func (s *stubSysCredRepo) All(_ context.Context, userID string) (extSysUserCache.SysCredentials, error) {
	return make(extSysUserCache.SysCredentials), nil
}
func (s *stubSysCredRepo) Set(_ context.Context, userID, sysCode, token string) error {
	if s.setErr != nil {
		return s.setErr
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.store[userID+"|"+sysCode] = &extSysUserCache.SysCredential{Token: token, UpdatedAt: time.Now().Unix()}
	return nil
}
func (s *stubSysCredRepo) Delete(_ context.Context, _, _ string) error { return nil }
func (s *stubSysCredRepo) GetElectricityCredential(_ context.Context) (map[string]string, error) {
	return nil, nil
}
func (s *stubSysCredRepo) SetElectricityCredential(_ context.Context, _ map[string]string) error {
	return nil
}

var _ extSysUserCache.SysCredentialRepoInterface = (*stubSysCredRepo)(nil)

type stubSessionCache struct {
	mu           sync.Mutex
	sessions     map[string]*wiseDomain.Session
	portals      map[string]string
	getErr       error
	getPortalErr error
	delErr       error
	setErr       error
	setPortalErr error
}

func newStubSessionCache() *stubSessionCache {
	return &stubSessionCache{sessions: make(map[string]*wiseDomain.Session), portals: make(map[string]string)}
}

func (c *stubSessionCache) GetSession(_ context.Context, key string) (*wiseDomain.Session, error) {
	if c.getErr != nil {
		return nil, c.getErr
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.sessions[key], nil
}
func (c *stubSessionCache) SetSession(_ context.Context, key string, session *wiseDomain.Session, _ time.Duration) error {
	if c.setErr != nil {
		return c.setErr
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sessions[key] = session
	return nil
}
func (c *stubSessionCache) DelSession(_ context.Context, key string) error {
	if c.delErr != nil {
		return c.delErr
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.sessions, key)
	return nil
}
func (c *stubSessionCache) GetPortal(_ context.Context, key string) (string, error) {
	if c.getPortalErr != nil {
		return "", c.getPortalErr
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.portals[key], nil
}
func (c *stubSessionCache) SetPortal(_ context.Context, key, portalURL string, _ time.Duration) error {
	if c.setPortalErr != nil {
		return c.setPortalErr
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.portals[key] = portalURL
	return nil
}

func newSession() *wiseDomain.Session {
	return &wiseDomain.Session{
		PortalURL: "https://88wise.com/am/test?b=123&i=456",
		SiteID:    267,
		PurseNum:  2843,
		Cookies:   map[string]string{"userToken": "mock", "User": "mock-user"},
	}
}

// newTestService 构造被测服务，绑定校园账号 acc1，测试默认带请求头 token（跳过 CAS 登录）。
func newTestService(t *testing.T, gw *stubWiseGateway, cache wiseCache.SessionCacheRepoInterface) *Service {
	t.Helper()
	return newTestServiceWithCred(t, gw, cache, newStubSysCredRepo())
}

// newTestServiceWithCred 允许注入凭证缓存替身，覆盖 resolveToken 的缓存异常分支。
func newTestServiceWithCred(t *testing.T, gw *stubWiseGateway, cache wiseCache.SessionCacheRepoInterface, cred *stubSysCredRepo) *Service {
	t.Helper()
	enc, err := credential.EncryptSysPassword("pass1")
	require.NoError(t, err)
	resolver := credential.NewResolver(&stubExtUserRepo{
		user: &extSysUserDB.SysUser{Username: "acc1", Password: enc},
	})
	cas := &stubCASLoginer{
		loginFunc: func(_ context.Context, _, _, _ string) (string, error) {
			return "cas-token", nil
		},
	}
	return NewService(gw, cache, cred, cas, resolver)
}

// ---------- ScanDevice ----------

func TestScanDeviceSuccess(t *testing.T) {
	gw := &stubWiseGateway{
		loginFunc: func(_ context.Context, portalURL, _ string) (*wiseDomain.Session, error) {
			sess := newSession()
			sess.PortalURL = portalURL
			return sess, nil
		},
		scanPosFunc: func(_ context.Context, _ string, _ map[string]string) (*wiseDomain.ScanPosResponse, error) {
			return &wiseDomain.ScanPosResponse{
				Site: wiseDomain.ScanSite{ID: 267, Name: "安徽工业大学"},
				Pos: wiseDomain.ScanPos{
					ID:     163315,
					Name:   "J1-401",
					Num:    17104,
					Mode:   wiseDomain.PosMode{ID: 1001, Name: "单路控水"},
					Status: wiseDomain.PosStatus{Online: true},
				},
			}, nil
		},
	}
	cache := newStubSessionCache()
	svc := newTestService(t, gw, cache)

	result, appErr := svc.ScanDevice(ctxWithCreds(), "u1", "header-token", "https://88wise.com/am/test?b=123&i=456")
	require.Nil(t, appErr)
	require.NotNil(t, result)

	assert.Equal(t, "安徽工业大学", result.SiteName)
	assert.Equal(t, 267, result.SiteID)
	assert.Equal(t, 163315, result.PosID)
	assert.Equal(t, "J1-401", result.PosName)
	assert.Equal(t, 17104, result.PosNum)
	assert.Equal(t, "单路控水", result.ModeName)
	assert.True(t, result.Online)

	// 会话按后端 userID 缓存
	require.Len(t, cache.sessions, 1)
	assert.NotNil(t, cache.sessions["u1"])
	assert.Equal(t, "https://88wise.com/am/test?b=123&i=456", cache.portals["u1"])
}

// TestScanDeviceReloginAfterCachedSessionRejected 回归：缓存的 88wise 会话被上游提前吊销时
// （TTL 无法感知），扫码必须清缓存 → 用缓存的 portal 重登一次 → 重试，而不是把上游错误直接抛给用户。
func TestScanDeviceReloginAfterCachedSessionRejected(t *testing.T) {
	var scanCalls, loginCalls atomic.Int64
	gw := &stubWiseGateway{
		loginFunc: func(_ context.Context, portalURL, _ string) (*wiseDomain.Session, error) {
			loginCalls.Add(1)
			sess := newSession()
			sess.PortalURL = portalURL
			return sess, nil
		},
		scanPosFunc: func(_ context.Context, _ string, _ map[string]string) (*wiseDomain.ScanPosResponse, error) {
			if scanCalls.Add(1) == 1 {
				return nil, errors.New("session expired")
			}
			return &wiseDomain.ScanPosResponse{
				Site: wiseDomain.ScanSite{ID: 267, Name: "安徽工业大学"},
				Pos:  wiseDomain.ScanPos{ID: 163315, Name: "J1-401", Mode: wiseDomain.PosMode{ID: 1001}},
			}, nil
		},
	}
	cache := newStubSessionCache()
	cache.sessions["u1"] = newSession()
	cache.portals["u1"] = newSession().PortalURL
	svc := newTestService(t, gw, cache)

	result, appErr := svc.ScanDevice(ctxWithCreds(), "u1", "header-token", newSession().PortalURL)
	require.Nil(t, appErr)
	require.NotNil(t, result)
	assert.Equal(t, "安徽工业大学", result.SiteName)
	assert.Equal(t, int64(2), scanCalls.Load(), "应重试一次扫码")
	assert.Equal(t, int64(1), loginCalls.Load(), "应用缓存的 portal 重登一次")
}

func TestScanDeviceReusesCachedSession(t *testing.T) {
	gw := &stubWiseGateway{
		scanPosFunc: func(_ context.Context, _ string, _ map[string]string) (*wiseDomain.ScanPosResponse, error) {
			return &wiseDomain.ScanPosResponse{
				Site: wiseDomain.ScanSite{ID: 1, Name: "test"},
				Pos:  wiseDomain.ScanPos{Mode: wiseDomain.PosMode{ID: 1}},
			}, nil
		},
	}
	cache := newStubSessionCache()
	svc := newTestService(t, gw, cache)
	gw.loginFunc = func(_ context.Context, _, _ string) (*wiseDomain.Session, error) {
		t.Fatal("有缓存会话时不应重新登录")
		return nil, nil
	}
	cache.sessions["u1"] = newSession()

	result, appErr := svc.ScanDevice(ctxWithCreds(), "u1", "header-token", "https://88wise.com/am/new")
	require.Nil(t, appErr)
	require.NotNil(t, result)
	// 换了设备，portal 应更新
	assert.Equal(t, "https://88wise.com/am/new", cache.portals["u1"])
}

func TestScanDeviceCASLoginPath(t *testing.T) {
	// 未带请求头 token：应走 CAS 登录拿到 token 再建会话
	gw := &stubWiseGateway{
		loginFunc: func(_ context.Context, _, token string) (*wiseDomain.Session, error) {
			assert.Equal(t, "cas-token", token, "应使用 CAS 登录得到的 token")
			return newSession(), nil
		},
		scanPosFunc: func(_ context.Context, _ string, _ map[string]string) (*wiseDomain.ScanPosResponse, error) {
			return &wiseDomain.ScanPosResponse{
				Site: wiseDomain.ScanSite{ID: 1, Name: "test"},
				Pos:  wiseDomain.ScanPos{Mode: wiseDomain.PosMode{ID: 1}},
			}, nil
		},
	}
	cache := newStubSessionCache()
	svc := newTestService(t, gw, cache)

	result, appErr := svc.ScanDevice(ctxWithCreds(), "u1", "", "https://88wise.com/am/test")
	require.Nil(t, appErr)
	require.NotNil(t, result)
}

func TestScanDeviceLoginFailure(t *testing.T) {
	gw := &stubWiseGateway{
		loginFunc: func(_ context.Context, _, _ string) (*wiseDomain.Session, error) {
			return nil, fmt.Errorf("CAS login failed")
		},
	}
	cache := newStubSessionCache()
	svc := newTestService(t, gw, cache)

	result, appErr := svc.ScanDevice(ctxWithCreds(), "u1", "header-token", "https://88wise.com/am/test")
	assert.NotNil(t, appErr)
	assert.Nil(t, result)
}

// ---------- idToken 解析与 CAS 登录频率控制 ----------

// newAuthIdentityService 构造被测服务：绑定校园账号 acc1，CAS 登录行为由 loginFunc 注入；返回共享的会话缓存和凭证缓存。
func newAuthIdentityService(t *testing.T, loginFunc func(ctx context.Context, username, password, serviceURL string) (string, error)) (*Service, *stubSessionCache, *stubSysCredRepo) {
	t.Helper()
	enc, err := credential.EncryptSysPassword("pass1")
	require.NoError(t, err)
	resolver := credential.NewResolver(&stubExtUserRepo{
		user: &extSysUserDB.SysUser{Username: "acc1", Password: enc},
	})
	cache := newStubSessionCache()
	sysCred := newStubSysCredRepo()
	return NewService(&stubWiseGateway{}, cache, sysCred, &stubCASLoginer{loginFunc: loginFunc}, resolver), cache, sysCred
}

func TestResolveTokenRetriesCASLoginOnceOnFailure(t *testing.T) {
	calls := 0
	svc, _, _ := newAuthIdentityService(t, func(_ context.Context, _, _, _ string) (string, error) {
		calls++
		if calls == 1 {
			return "", errors.New("execution 过期")
		}
		return "cas-token-2", nil
	})

	token, appErr := svc.resolveToken(ctxWithCreds(), &identity{account: "acc1", password: "pass1"}, "u1", "")
	require.Nil(t, appErr)
	assert.Equal(t, "cas-token-2", token)
	assert.Equal(t, 2, calls, "CAS 登录失败后应自动重试一次")
}

func TestResolveTokenReturnsErrorWhenRetryAlsoFails(t *testing.T) {
	calls := 0
	svc, _, _ := newAuthIdentityService(t, func(_ context.Context, _, _, _ string) (string, error) {
		calls++
		return "", errors.New("CAS 不可达")
	})

	_, appErr := svc.resolveToken(ctxWithCreds(), &identity{account: "acc1", password: "pass1"}, "u1", "")
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
	assert.Contains(t, appErr.Message, "获取idToken失败")
	assert.Equal(t, 2, calls, "重试也失败时仍应向上返回错误")
}

func TestResolveTokenUsesHeaderTokenWithoutCASLogin(t *testing.T) {
	calls := 0
	svc, _, _ := newAuthIdentityService(t, func(_ context.Context, _, _, _ string) (string, error) {
		calls++
		return "cas-token", nil
	})

	token, appErr := svc.resolveToken(ctxWithCreds(), &identity{account: "acc1", password: "pass1"}, "u1", "header-token")
	require.Nil(t, appErr)
	assert.Equal(t, "header-token", token)
	assert.Equal(t, 0, calls, "带请求头 token 时不应触发 CAS 登录")
}

// TestResolveTokenStoresHeaderTokenInSysCredRepo 请求头 token 应持久化，供后续无请求头请求复用。
func TestResolveTokenStoresHeaderTokenInSysCredRepo(t *testing.T) {
	svc, _, sysCred := newAuthIdentityService(t, func(context.Context, string, string, string) (string, error) {
		t.Fatal("带请求头 token 时不应触发 CAS 登录")
		return "", nil
	})

	token, appErr := svc.resolveToken(ctxWithCreds(), &identity{account: "acc1", password: "pass1"}, "u1", "header-token")
	require.Nil(t, appErr)
	assert.Equal(t, "header-token", token)
	require.NotNil(t, sysCred.store["u1|wise"], "请求头 token 应写入凭证缓存")
	assert.Equal(t, "header-token", sysCred.store["u1|wise"].Token)
}

func TestResolveTokenUsesCachedTokenFromSysCredRepo(t *testing.T) {
	calls := 0
	svc, _, sysCred := newAuthIdentityService(t, func(_ context.Context, _, _, _ string) (string, error) {
		calls++
		return "new-cas-token", nil
	})
	// 预置缓存 token
	sysCred.store["u1|wise"] = &extSysUserCache.SysCredential{Token: "cached-token"}

	token, appErr := svc.resolveToken(ctxWithCreds(), &identity{account: "acc1", password: "pass1"}, "u1", "")
	require.Nil(t, appErr)
	assert.Equal(t, "cached-token", token)
	assert.Equal(t, 0, calls, "凭证缓存命中时不应触发 CAS 登录")
}

// TestEnsureSessionUsesCachedSessionWithoutCASLogin 回归：会话缓存命中时不应触发 CAS 登录。
func TestEnsureSessionUsesCachedSessionWithoutCASLogin(t *testing.T) {
	calls := 0
	svc, cache, _ := newAuthIdentityService(t, func(_ context.Context, _, _, _ string) (string, error) {
		calls++
		return "cas-token", nil
	})
	cache.sessions["u1"] = newSession()

	_, appErr := svc.ensureSession(ctxWithCreds(), "u1", "")
	require.Nil(t, appErr)
	assert.Equal(t, 0, calls, "会话缓存命中时不应触发 CAS 登录")
}

// TestScanDeviceReusesCachedSessionWithoutCASLogin 回归：已建立会话后再次扫码不应触发 CAS 登录。
func TestScanDeviceReusesCachedSessionWithoutCASLogin(t *testing.T) {
	calls := 0
	svc, cache, _ := newAuthIdentityService(t, func(_ context.Context, _, _, _ string) (string, error) {
		calls++
		return "cas-token", nil
	})
	svc.client = &stubWiseGateway{
		scanPosFunc: func(_ context.Context, _ string, _ map[string]string) (*wiseDomain.ScanPosResponse, error) {
			return &wiseDomain.ScanPosResponse{
				Site: wiseDomain.ScanSite{ID: 1, Name: "test"},
				Pos:  wiseDomain.ScanPos{Mode: wiseDomain.PosMode{ID: 1}},
			}, nil
		},
	}
	cache.sessions["u1"] = newSession()

	result, appErr := svc.ScanDevice(ctxWithCreds(), "u1", "", "https://88wise.com/am/new")
	require.Nil(t, appErr)
	require.NotNil(t, result)
	assert.Equal(t, 0, calls, "会话缓存命中时再次扫码不应触发 CAS 登录")
	assert.Equal(t, "https://88wise.com/am/new", cache.portals["u1"])
}

func TestScanDeviceUnboundAccount(t *testing.T) {
	resolver := credential.NewResolver(&stubExtUserRepo{err: dbutil.ErrNotFound})
	svc := NewService(&stubWiseGateway{}, newStubSessionCache(), newStubSysCredRepo(), &stubCASLoginer{}, resolver)

	// 不注入凭证 → 无绑定 → NOT_BOUND
	result, appErr := svc.ScanDevice(context.Background(), "u1", "header-token", "https://88wise.com/am/test")
	assert.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeNotBound, appErr.Code)
}

func TestScanDeviceCachedSessionDoesNotOutliveBinding(t *testing.T) {
	resolver := credential.NewResolver(&stubExtUserRepo{err: dbutil.ErrNotFound})
	cache := newStubSessionCache()
	cache.sessions["u1"] = newSession()
	called := false
	gw := &stubWiseGateway{scanPosFunc: func(_ context.Context, _ string, _ map[string]string) (*wiseDomain.ScanPosResponse, error) {
		called = true
		return nil, nil
	}}
	svc := NewService(gw, cache, newStubSysCredRepo(), &stubCASLoginer{}, resolver)

	// 不注入凭证 → 绑定已删除，旧 session 不应被使用
	result, appErr := svc.ScanDevice(context.Background(), "u1", "header-token", "https://88wise.com/am/test")
	assert.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeNotBound, appErr.Code)
	assert.False(t, called, "绑定已删除时不应复用旧 session 扫码")
}

// ---------- Pay ----------

// TestPayFailureInvalidatesSessionWithoutReplay mutation 失败不得重放，但必须清掉失效会话，
// 否则用户在 TTL 到期前重试会一直撞同一个死会话。
func TestPayFailureInvalidatesSessionWithoutReplay(t *testing.T) {
	var purseCalls atomic.Int64
	gw := &stubWiseGateway{
		selectPurseFunc: func(_ context.Context, _, _ int, _ map[string]string) (*wiseDomain.PurseInfo, error) {
			purseCalls.Add(1)
			return nil, errors.New("session expired")
		},
	}
	cache := newStubSessionCache()
	cache.sessions["u1"] = newSession()
	svc := newTestService(t, gw, cache)

	result, appErr := svc.Pay(ctxWithCreds(), "u1", "header-token", &PayRequest{PosID: 123, OptionIndex: 0})
	require.NotNil(t, appErr)
	require.Nil(t, result)
	assert.Equal(t, int64(1), purseCalls.Load(), "mutation 不得重放")
	assert.Nil(t, cache.sessions["u1"], "失效会话应被清除，供下次请求重建")
}

// TestPayBusinessErrorKeepsSession 上游业务错误（如余额不足）不是会话问题，不得误清会话。
func TestPayBusinessErrorKeepsSession(t *testing.T) {
	gw := &stubWiseGateway{
		selectPurseFunc: func(_ context.Context, _, _ int, _ map[string]string) (*wiseDomain.PurseInfo, error) {
			return &wiseDomain.PurseInfo{}, nil
		},
		getQuoteFunc: func(_ context.Context, _, _, _ int, _ map[string]string) (*wiseDomain.QuoteResponse, error) {
			return &wiseDomain.QuoteResponse{Options: []wiseDomain.QuoteOption{{Index: 0, Qty: 1, Price: 1, Active: true}}}, nil
		},
		startOrderFunc: func(_ context.Context, _ *wiseDomain.StartOrderRequest, _ map[string]string) (*wiseDomain.StartOrderResponse, error) {
			return nil, &wiseDomain.WiseAPIError{Code: 2001, Msg: "余额不足"}
		},
	}
	cache := newStubSessionCache()
	cache.sessions["u1"] = newSession()
	svc := newTestService(t, gw, cache)

	_, appErr := svc.Pay(ctxWithCreds(), "u1", "header-token", &PayRequest{PosID: 123, OptionIndex: 0})
	require.NotNil(t, appErr)
	assert.Equal(t, "余额不足", appErr.Message)
	assert.NotNil(t, cache.sessions["u1"], "业务错误不得清会话")
}

// TestCtrlOrderPortFailureInvalidatesSession 控制端口失败同样只清会话、不重放。
func TestCtrlOrderPortFailureInvalidatesSession(t *testing.T) {
	var ctrlCalls atomic.Int64
	gw := &stubWiseGateway{
		cmdCtrlOrderPortFunc: func(_ context.Context, _ *wiseDomain.CmdCtrlOrderPortRequest, _ map[string]string) error {
			ctrlCalls.Add(1)
			return errors.New("session expired")
		},
	}
	cache := newStubSessionCache()
	cache.sessions["u1"] = newSession()
	svc := newTestService(t, gw, cache)

	appErr := svc.CtrlOrderPort(ctxWithCreds(), "u1", "header-token", &wiseDomain.CmdCtrlOrderPortRequest{})
	require.NotNil(t, appErr)
	assert.Equal(t, int64(1), ctrlCalls.Load(), "mutation 不得重放")
	assert.Nil(t, cache.sessions["u1"], "失效会话应被清除")
}

func TestPaySuccess(t *testing.T) {
	gw := &stubWiseGateway{
		selectPurseFunc: func(_ context.Context, _, _ int, _ map[string]string) (*wiseDomain.PurseInfo, error) {
			return &wiseDomain.PurseInfo{}, nil
		},
		getQuoteFunc: func(_ context.Context, _, _, _ int, _ map[string]string) (*wiseDomain.QuoteResponse, error) {
			return &wiseDomain.QuoteResponse{
				Options: []wiseDomain.QuoteOption{
					{Index: 0, Qty: 1, Price: 1, Active: true},
				},
			}, nil
		},
		startOrderFunc: func(_ context.Context, req *wiseDomain.StartOrderRequest, _ map[string]string) (*wiseDomain.StartOrderResponse, error) {
			assert.Equal(t, 10, req.Type)
			assert.Equal(t, 0, req.OptionIndex)
			return &wiseDomain.StartOrderResponse{Serial: "S001"}, nil
		},
	}
	cache := newStubSessionCache()
	svc := newTestService(t, gw, cache)
	cache.sessions["u1"] = newSession()

	result, appErr := svc.Pay(ctxWithCreds(), "u1", "header-token", &PayRequest{PosID: 123, OptionIndex: 0})
	assert.Nil(t, appErr)
	require.NotNil(t, result)
	assert.Equal(t, "S001", result.Serial)
}

func TestPayInvalidOption(t *testing.T) {
	gw := &stubWiseGateway{
		selectPurseFunc: func(_ context.Context, _, _ int, _ map[string]string) (*wiseDomain.PurseInfo, error) {
			return &wiseDomain.PurseInfo{}, nil
		},
		getQuoteFunc: func(_ context.Context, _, _, _ int, _ map[string]string) (*wiseDomain.QuoteResponse, error) {
			return &wiseDomain.QuoteResponse{
				Options: []wiseDomain.QuoteOption{
					{Index: 0, Qty: 1, Price: 1, Active: true},
				},
			}, nil
		},
	}
	cache := newStubSessionCache()
	svc := newTestService(t, gw, cache)
	cache.sessions["u1"] = newSession()

	result, appErr := svc.Pay(ctxWithCreds(), "u1", "header-token", &PayRequest{PosID: 123, OptionIndex: 99})
	assert.NotNil(t, appErr)
	assert.Nil(t, result)
}

func TestPayAlipayType(t *testing.T) {
	gw := &stubWiseGateway{
		selectPurseFunc: func(_ context.Context, _, _ int, _ map[string]string) (*wiseDomain.PurseInfo, error) {
			return &wiseDomain.PurseInfo{}, nil
		},
		getQuoteFunc: func(_ context.Context, _, _, _ int, _ map[string]string) (*wiseDomain.QuoteResponse, error) {
			return &wiseDomain.QuoteResponse{
				Options: []wiseDomain.QuoteOption{
					{Index: 0, Qty: 1, Price: 1, Active: true},
				},
			}, nil
		},
		startOrderFunc: func(_ context.Context, req *wiseDomain.StartOrderRequest, _ map[string]string) (*wiseDomain.StartOrderResponse, error) {
			assert.Equal(t, 3, req.Type, "支付宝支付类型码应为 3")
			return &wiseDomain.StartOrderResponse{Serial: "S002"}, nil
		},
	}
	cache := newStubSessionCache()
	svc := newTestService(t, gw, cache)
	cache.sessions["u1"] = newSession()

	result, appErr := svc.Pay(ctxWithCreds(), "u1", "header-token", &PayRequest{PosID: 123, OptionIndex: 0, PayType: "alipay"})
	assert.Nil(t, appErr)
	assert.NotNil(t, result)
}

func TestPayEffectUnknown(t *testing.T) {
	gw := &stubWiseGateway{
		selectPurseFunc: func(context.Context, int, int, map[string]string) (*wiseDomain.PurseInfo, error) {
			return &wiseDomain.PurseInfo{}, nil
		},
		getQuoteFunc: func(context.Context, int, int, int, map[string]string) (*wiseDomain.QuoteResponse, error) {
			return &wiseDomain.QuoteResponse{Options: []wiseDomain.QuoteOption{{Index: 0, Qty: 1, Price: 1, Active: true}}}, nil
		},
		startOrderFunc: func(context.Context, *wiseDomain.StartOrderRequest, map[string]string) (*wiseDomain.StartOrderResponse, error) {
			return nil, operationoutcome.MarkEffectUnknown(errors.New("response lost"))
		},
	}
	cache := newStubSessionCache()
	cache.sessions["u1"] = newSession()
	svc := newTestService(t, gw, cache)

	result, appErr := svc.Pay(ctxWithCreds(), "u1", "header-token", &PayRequest{PosID: 123, OptionIndex: 0})

	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamEffectUnknown, appErr.Code)
	assert.Contains(t, appErr.Message, "勿直接重复提交")
}

// ---------- CtrlOrderPort / TodayOrders ----------

func TestTodayOrdersSuccess(t *testing.T) {
	gw := &stubWiseGateway{
		queryOrderListFunc: func(_ context.Context, _ map[string]string) ([]wiseDomain.OrderListResponse, error) {
			return []wiseDomain.OrderListResponse{
				{
					Serial:     "S001",
					CreateDate: "2025-01-01 12:00:00",
					Scene:      wiseDomain.TypeInfo{ID: 1, Name: "洗浴"},
					Pos:        wiseDomain.OrderPos{ID: 1, Name: "J1-401"},
					Prepay:     5.0,
					ActualPay:  4.5,
					State:      wiseDomain.TypeInfo{Name: "已完成"},
				},
			}, nil
		},
	}
	cache := newStubSessionCache()
	svc := newTestService(t, gw, cache)
	cache.sessions["u1"] = newSession()

	result, appErr := svc.TodayOrders(ctxWithCreds(), "u1", "header-token")
	require.Nil(t, appErr)
	require.Len(t, result, 1)
	assert.Equal(t, "S001", result[0].Serial)
	assert.Equal(t, "洗浴", result[0].SceneName)
	assert.Equal(t, "1 J1-401", result[0].PosName)
	assert.Equal(t, 5.0, result[0].Prepay)
	assert.Equal(t, 4.5, result[0].ActualPay)
}

func TestCtrlOrderPortWithoutSession(t *testing.T) {
	gw := &stubWiseGateway{}
	cache := newStubSessionCache()
	svc := newTestService(t, gw, cache)

	appErr := svc.CtrlOrderPort(ctxWithCreds(), "u1", "header-token", &wiseDomain.CmdCtrlOrderPortRequest{
		Serial: "S1", OrderAct: wiseDomain.OrderActStop,
	})
	require.NotNil(t, appErr)
	// 未扫码建立会话是客户端前置条件，不能复用 UNAUTHORIZED（那会让客户端登出）。
	assert.Equal(t, apperror.ErrCodeBadRequest, appErr.Code)
}

func TestCtrlOrderPortUpstreamError(t *testing.T) {
	gw := &stubWiseGateway{
		cmdCtrlOrderPortFunc: func(_ context.Context, _ *wiseDomain.CmdCtrlOrderPortRequest, _ map[string]string) error {
			return errors.New("upstream down")
		},
	}
	cache := newStubSessionCache()
	svc := newTestService(t, gw, cache)
	cache.sessions["u1"] = newSession()

	appErr := svc.CtrlOrderPort(ctxWithCreds(), "u1", "header-token", &wiseDomain.CmdCtrlOrderPortRequest{
		Serial: "S1", OrderAct: wiseDomain.OrderActStop,
	})
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
}

func TestCtrlOrderPortEffectUnknown(t *testing.T) {
	gw := &stubWiseGateway{cmdCtrlOrderPortFunc: func(context.Context, *wiseDomain.CmdCtrlOrderPortRequest, map[string]string) error {
		return operationoutcome.MarkEffectUnknown(errors.New("response lost"))
	}}
	cache := newStubSessionCache()
	cache.sessions["u1"] = newSession()
	svc := newTestService(t, gw, cache)

	appErr := svc.CtrlOrderPort(ctxWithCreds(), "u1", "header-token", &wiseDomain.CmdCtrlOrderPortRequest{Serial: "S1", OrderAct: wiseDomain.OrderActStop})

	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamEffectUnknown, appErr.Code)
}

// TestCtrlOrderPortCachedSessionDoesNotOutliveBinding 回归：解绑智慧校园后旧 88wise session 不能继续控制设备。
func TestCtrlOrderPortCachedSessionDoesNotOutliveBinding(t *testing.T) {
	resolver := credential.NewResolver(&stubExtUserRepo{err: dbutil.ErrNotFound})
	cache := newStubSessionCache()
	cache.sessions["u1"] = newSession()
	called := false
	gw := &stubWiseGateway{
		cmdCtrlOrderPortFunc: func(_ context.Context, _ *wiseDomain.CmdCtrlOrderPortRequest, _ map[string]string) error {
			called = true
			return nil
		},
	}
	svc := NewService(gw, cache, newStubSysCredRepo(), &stubCASLoginer{}, resolver)

	// 不注入凭证 → 绑定已删除，旧 session 不应被使用
	appErr := svc.CtrlOrderPort(context.Background(), "u1", "header-token", &wiseDomain.CmdCtrlOrderPortRequest{
		Serial: "S1", OrderAct: wiseDomain.OrderActStop,
	})
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeNotBound, appErr.Code)
	assert.False(t, called, "绑定已删除时不应复用旧 session 控制设备")
}

// ---------- 覆盖补齐：缓存异常与失败分支 ----------

// TestScanDeviceSessionCacheReadError 会话缓存读取失败 → INTERNAL，不建会话、不打上游。
func TestScanDeviceSessionCacheReadError(t *testing.T) {
	cache := newStubSessionCache()
	cache.getErr = errors.New("redis down")
	svc := newTestService(t, &stubWiseGateway{}, cache)

	_, appErr := svc.ScanDevice(ctxWithCreds(), "u1", "header-token", "https://88wise.com/am/x")

	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeInternal, appErr.Code)
	assert.Equal(t, "读取会话缓存失败", appErr.Message)
}

// TestScanDeviceRetryAlsoFails 重登后重试仍失败 → 原样返回上游错误，不吞。
func TestScanDeviceRetryAlsoFails(t *testing.T) {
	gw := &stubWiseGateway{
		loginFunc: func(_ context.Context, portalURL, _ string) (*wiseDomain.Session, error) {
			sess := newSession()
			sess.PortalURL = portalURL
			return sess, nil
		},
		scanPosFunc: func(context.Context, string, map[string]string) (*wiseDomain.ScanPosResponse, error) {
			return nil, errors.New("upstream down")
		},
	}
	cache := newStubSessionCache()
	cache.sessions["u1"] = newSession()
	cache.portals["u1"] = newSession().PortalURL
	svc := newTestService(t, gw, cache)

	_, appErr := svc.ScanDevice(ctxWithCreds(), "u1", "header-token", newSession().PortalURL)

	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
	assert.Equal(t, "识别设备失败", appErr.Message)
}

// TestTodayOrdersReloginAfterCachedSessionRejected 订单查询与扫码一样具备会话恢复。
func TestTodayOrdersReloginAfterCachedSessionRejected(t *testing.T) {
	var calls, logins atomic.Int64
	gw := &stubWiseGateway{
		loginFunc: func(_ context.Context, portalURL, _ string) (*wiseDomain.Session, error) {
			logins.Add(1)
			sess := newSession()
			sess.PortalURL = portalURL
			return sess, nil
		},
		queryOrderListFunc: func(context.Context, map[string]string) ([]wiseDomain.OrderListResponse, error) {
			if calls.Add(1) == 1 {
				return nil, errors.New("session expired")
			}
			return []wiseDomain.OrderListResponse{{Serial: "S1"}}, nil
		},
	}
	cache := newStubSessionCache()
	cache.sessions["u1"] = newSession()
	cache.portals["u1"] = newSession().PortalURL
	svc := newTestService(t, gw, cache)

	orders, appErr := svc.TodayOrders(ctxWithCreds(), "u1", "header-token")

	require.Nil(t, appErr)
	require.Len(t, orders, 1)
	assert.Equal(t, int64(2), calls.Load(), "应重试一次查询")
	assert.Equal(t, int64(1), logins.Load(), "应重登一次")
}

// TestTodayOrdersRefreshWithoutPortal 会话失效且无 portal（从未扫码）→ 明确要求重新扫码，不误报上游错误。
func TestTodayOrdersRefreshWithoutPortal(t *testing.T) {
	gw := &stubWiseGateway{queryOrderListFunc: func(context.Context, map[string]string) ([]wiseDomain.OrderListResponse, error) {
		return nil, errors.New("session expired")
	}}
	cache := newStubSessionCache()
	cache.sessions["u1"] = newSession() // 无 portal
	svc := newTestService(t, gw, cache)

	_, appErr := svc.TodayOrders(ctxWithCreds(), "u1", "header-token")

	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeBadRequest, appErr.Code)
	assert.Equal(t, "请先扫码建立会话", appErr.Message)
}

// TestLoginSetSessionFailure 建会话后写缓存失败 → INTERNAL（不静默成功）。
func TestLoginSetSessionFailure(t *testing.T) {
	gw := &stubWiseGateway{loginFunc: func(context.Context, string, string) (*wiseDomain.Session, error) {
		return newSession(), nil
	}}
	cache := newStubSessionCache()
	cache.portals["u1"] = newSession().PortalURL
	cache.setErr = errors.New("redis down")
	svc := newTestService(t, gw, cache)

	_, appErr := svc.TodayOrders(ctxWithCreds(), "u1", "header-token")

	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeInternal, appErr.Code)
	assert.Equal(t, "缓存会话失败", appErr.Message)
}

// TestLoginSetPortalFailure 建会话后写 portal 失败 → INTERNAL。
func TestLoginSetPortalFailure(t *testing.T) {
	gw := &stubWiseGateway{loginFunc: func(context.Context, string, string) (*wiseDomain.Session, error) {
		return newSession(), nil
	}}
	cache := newStubSessionCache()
	cache.portals["u1"] = newSession().PortalURL
	cache.setPortalErr = errors.New("redis down")
	svc := newTestService(t, gw, cache)

	_, appErr := svc.Pay(ctxWithCreds(), "u1", "header-token", &PayRequest{PosID: 1, OptionIndex: 0})

	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeInternal, appErr.Code)
	assert.Equal(t, "缓存portal失败", appErr.Message)
}

// TestInvalidateSessionDelFailureDoesNotMaskUpstreamError 清缓存失败只记日志，不掩盖原始上游错误。
func TestInvalidateSessionDelFailureDoesNotMaskUpstreamError(t *testing.T) {
	gw := &stubWiseGateway{
		cmdCtrlOrderPortFunc: func(context.Context, *wiseDomain.CmdCtrlOrderPortRequest, map[string]string) error {
			return errors.New("session expired")
		},
	}
	cache := newStubSessionCache()
	cache.sessions["u1"] = newSession()
	cache.delErr = errors.New("redis down")
	svc := newTestService(t, gw, cache)

	appErr := svc.CtrlOrderPort(ctxWithCreds(), "u1", "header-token",
		&wiseDomain.CmdCtrlOrderPortRequest{Serial: "S1", OrderAct: wiseDomain.OrderActStop})

	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
	assert.Equal(t, "控制端口失败", appErr.Message)
}

// TestResolveTokenCredCacheReadError 无请求头 token 且凭证缓存读取失败 → INTERNAL。
func TestResolveTokenCredCacheReadError(t *testing.T) {
	cred := newStubSysCredRepo()
	cred.getErr = errors.New("redis down")
	cache := newStubSessionCache()
	cache.portals["u1"] = newSession().PortalURL
	svc := newTestServiceWithCred(t, &stubWiseGateway{}, cache, cred)

	_, appErr := svc.TodayOrders(ctxWithCreds(), "u1", "")

	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeInternal, appErr.Code)
	assert.Equal(t, "读取凭证缓存失败", appErr.Message)
}

// TestResolveTokenHeaderTokenStoreError 请求头 token 回写缓存失败 → INTERNAL。
func TestResolveTokenHeaderTokenStoreError(t *testing.T) {
	cred := newStubSysCredRepo()
	cred.setErr = errors.New("redis down")
	cache := newStubSessionCache()
	cache.portals["u1"] = newSession().PortalURL
	svc := newTestServiceWithCred(t, &stubWiseGateway{}, cache, cred)

	_, appErr := svc.TodayOrders(ctxWithCreds(), "u1", "header-token")

	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeInternal, appErr.Code)
	assert.Equal(t, "缓存88wise idToken失败", appErr.Message)
}

// coldStartCache 冷启动缓存：并发调用全部阻塞到齐后一起 miss，复现并发冷启动窗口。
type coldStartCache struct {
	*stubSessionCache
	ready   chan struct{}
	release chan struct{}
}

func (c *coldStartCache) GetSession(context.Context, string) (*wiseDomain.Session, error) {
	c.ready <- struct{}{}
	<-c.release
	return nil, nil
}

// TestConcurrentColdStartDuplicateLogins 记录当前缺口：冷缓存下同用户并发请求各自建立一次 88wise 会话
// （无 singleflight 合并），对应上游登录风控风险。补上并发合并后本断言应改为 loginCalls == 1。
func TestConcurrentColdStartDuplicateLogins(t *testing.T) {
	const concurrency = 5
	var logins atomic.Int64
	gw := &stubWiseGateway{
		loginFunc: func(_ context.Context, portalURL, _ string) (*wiseDomain.Session, error) {
			logins.Add(1)
			sess := newSession()
			sess.PortalURL = portalURL
			return sess, nil
		},
		queryOrderListFunc: func(context.Context, map[string]string) ([]wiseDomain.OrderListResponse, error) {
			return nil, nil
		},
	}
	cache := &coldStartCache{
		stubSessionCache: newStubSessionCache(),
		ready:            make(chan struct{}, concurrency),
		release:          make(chan struct{}),
	}
	cache.portals["u1"] = newSession().PortalURL
	svc := newTestService(t, gw, cache)

	var wg sync.WaitGroup
	for range concurrency {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = svc.TodayOrders(ctxWithCreds(), "u1", "header-token")
		}()
	}
	for range concurrency {
		<-cache.ready
	}
	close(cache.release)
	wg.Wait()

	assert.Equal(t, int64(concurrency), logins.Load(), "当前实现无 singleflight：并发冷启动各自登录")
}

// TestScanDeviceSetPortalFailure 扫码入口写 portal 失败 → INTERNAL（不继续建会话）。
func TestScanDeviceSetPortalFailure(t *testing.T) {
	cache := newStubSessionCache()
	cache.setPortalErr = errors.New("redis down")
	svc := newTestService(t, &stubWiseGateway{}, cache)

	_, appErr := svc.ScanDevice(ctxWithCreds(), "u1", "header-token", "https://88wise.com/am/x")

	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeInternal, appErr.Code)
	assert.Equal(t, "缓存portal失败", appErr.Message)
}

// TestEnsureSessionPortalCacheReadError portal 缓存读取失败 → INTERNAL。
func TestEnsureSessionPortalCacheReadError(t *testing.T) {
	cache := newStubSessionCache()
	cache.getPortalErr = errors.New("redis down")
	svc := newTestService(t, &stubWiseGateway{}, cache)

	_, appErr := svc.TodayOrders(ctxWithCreds(), "u1", "header-token")

	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeInternal, appErr.Code)
	assert.Equal(t, "读取portal缓存失败", appErr.Message)
}

// TestPayQuoteFailureInvalidatesSession 计费选项获取失败同样清会话（mutation 不重放）。
func TestPayQuoteFailureInvalidatesSession(t *testing.T) {
	gw := &stubWiseGateway{
		selectPurseFunc: func(context.Context, int, int, map[string]string) (*wiseDomain.PurseInfo, error) {
			return &wiseDomain.PurseInfo{}, nil
		},
		getQuoteFunc: func(context.Context, int, int, int, map[string]string) (*wiseDomain.QuoteResponse, error) {
			return nil, errors.New("session expired")
		},
	}
	cache := newStubSessionCache()
	cache.sessions["u1"] = newSession()
	svc := newTestService(t, gw, cache)

	_, appErr := svc.Pay(ctxWithCreds(), "u1", "header-token", &PayRequest{PosID: 1, OptionIndex: 0})

	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
	assert.Equal(t, "获取计费选项失败", appErr.Message)
	assert.Nil(t, cache.sessions["u1"], "失败会话应被清除")
}

// TestResolveTokenCASLoginThenStoreFailure CAS 取得 idToken 后回写失败 → INTERNAL。
func TestResolveTokenCASLoginThenStoreFailure(t *testing.T) {
	cred := newStubSysCredRepo()
	cred.setErr = errors.New("redis down")
	cache := newStubSessionCache()
	cache.portals["u1"] = newSession().PortalURL
	svc := newTestServiceWithCred(t, &stubWiseGateway{}, cache, cred)

	_, appErr := svc.TodayOrders(ctxWithCreds(), "u1", "")

	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeInternal, appErr.Code)
	assert.Equal(t, "缓存凭证失败", appErr.Message)
}

// TestCtrlOrderPortSuccess 控制端口成功路径（无重试、会话保留）。
func TestCtrlOrderPortSuccess(t *testing.T) {
	gw := &stubWiseGateway{
		cmdCtrlOrderPortFunc: func(context.Context, *wiseDomain.CmdCtrlOrderPortRequest, map[string]string) error {
			return nil
		},
	}
	cache := newStubSessionCache()
	cache.sessions["u1"] = newSession()
	svc := newTestService(t, gw, cache)

	appErr := svc.CtrlOrderPort(ctxWithCreds(), "u1", "header-token",
		&wiseDomain.CmdCtrlOrderPortRequest{Serial: "S1", OrderAct: wiseDomain.OrderActStop})

	require.Nil(t, appErr)
	assert.NotNil(t, cache.sessions["u1"], "成功路径不得清会话")
}
