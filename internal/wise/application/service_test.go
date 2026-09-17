package application

import (
	"context"
	"errors"
	"fmt"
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
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
	store map[string]*extSysUserCache.SysCredential
}

func newStubSysCredRepo() *stubSysCredRepo {
	return &stubSysCredRepo{store: make(map[string]*extSysUserCache.SysCredential)}
}

func (s *stubSysCredRepo) Get(_ context.Context, userID, sysCode string) (*extSysUserCache.SysCredential, error) {
	return s.store[userID+"|"+sysCode], nil
}
func (s *stubSysCredRepo) All(_ context.Context, userID string) (extSysUserCache.SysCredentials, error) {
	return make(extSysUserCache.SysCredentials), nil
}
func (s *stubSysCredRepo) Set(_ context.Context, userID, sysCode, token string) error {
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
	sessions map[string]*wiseDomain.Session
	portals  map[string]string
}

func newStubSessionCache() *stubSessionCache {
	return &stubSessionCache{sessions: make(map[string]*wiseDomain.Session), portals: make(map[string]string)}
}

func (c *stubSessionCache) GetSession(_ context.Context, key string) (*wiseDomain.Session, error) {
	return c.sessions[key], nil
}
func (c *stubSessionCache) SetSession(_ context.Context, key string, session *wiseDomain.Session, _ time.Duration) error {
	c.sessions[key] = session
	return nil
}
func (c *stubSessionCache) DelSession(_ context.Context, key string) error {
	delete(c.sessions, key)
	return nil
}
func (c *stubSessionCache) GetPortal(_ context.Context, key string) (string, error) {
	return c.portals[key], nil
}
func (c *stubSessionCache) SetPortal(_ context.Context, key, portalURL string, _ time.Duration) error {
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
func newTestService(t *testing.T, gw *stubWiseGateway, cache *stubSessionCache) *Service {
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
	return NewService(gw, cache, newStubSysCredRepo(), cas, resolver)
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

	result, appErr := svc.ScanDevice(context.Background(), "u1", "header-token", "https://88wise.com/am/test?b=123&i=456")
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

	result, appErr := svc.ScanDevice(context.Background(), "u1", "header-token", newSession().PortalURL)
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

	result, appErr := svc.ScanDevice(context.Background(), "u1", "header-token", "https://88wise.com/am/new")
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

	result, appErr := svc.ScanDevice(context.Background(), "u1", "", "https://88wise.com/am/test")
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

	result, appErr := svc.ScanDevice(context.Background(), "u1", "header-token", "https://88wise.com/am/test")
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

	token, appErr := svc.resolveToken(context.Background(), &identity{account: "acc1", password: "pass1"}, "u1", "")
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

	_, appErr := svc.resolveToken(context.Background(), &identity{account: "acc1", password: "pass1"}, "u1", "")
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

	token, appErr := svc.resolveToken(context.Background(), &identity{account: "acc1", password: "pass1"}, "u1", "header-token")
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

	token, appErr := svc.resolveToken(context.Background(), &identity{account: "acc1", password: "pass1"}, "u1", "header-token")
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

	token, appErr := svc.resolveToken(context.Background(), &identity{account: "acc1", password: "pass1"}, "u1", "")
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

	_, appErr := svc.ensureSession(context.Background(), "u1", "")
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

	result, appErr := svc.ScanDevice(context.Background(), "u1", "", "https://88wise.com/am/new")
	require.Nil(t, appErr)
	require.NotNil(t, result)
	assert.Equal(t, 0, calls, "会话缓存命中时再次扫码不应触发 CAS 登录")
	assert.Equal(t, "https://88wise.com/am/new", cache.portals["u1"])
}

func TestScanDeviceUnboundAccount(t *testing.T) {
	resolver := credential.NewResolver(&stubExtUserRepo{err: dbutil.ErrNotFound})
	svc := NewService(&stubWiseGateway{}, newStubSessionCache(), newStubSysCredRepo(), &stubCASLoginer{}, resolver)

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

	result, appErr := svc.ScanDevice(context.Background(), "u1", "header-token", "https://88wise.com/am/test")
	assert.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeNotBound, appErr.Code)
	assert.False(t, called, "绑定已删除时不应复用旧 session 扫码")
}

// ---------- Pay ----------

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

	result, appErr := svc.Pay(context.Background(), "u1", "header-token", &PayRequest{PosID: 123, OptionIndex: 0})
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

	result, appErr := svc.Pay(context.Background(), "u1", "header-token", &PayRequest{PosID: 123, OptionIndex: 99})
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

	result, appErr := svc.Pay(context.Background(), "u1", "header-token", &PayRequest{PosID: 123, OptionIndex: 0, PayType: "alipay"})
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

	result, appErr := svc.Pay(context.Background(), "u1", "header-token", &PayRequest{PosID: 123, OptionIndex: 0})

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

	result, appErr := svc.TodayOrders(context.Background(), "u1", "header-token")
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

	appErr := svc.CtrlOrderPort(context.Background(), "u1", "header-token", &wiseDomain.CmdCtrlOrderPortRequest{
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

	appErr := svc.CtrlOrderPort(context.Background(), "u1", "header-token", &wiseDomain.CmdCtrlOrderPortRequest{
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

	appErr := svc.CtrlOrderPort(context.Background(), "u1", "header-token", &wiseDomain.CmdCtrlOrderPortRequest{Serial: "S1", OrderAct: wiseDomain.OrderActStop})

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

	appErr := svc.CtrlOrderPort(context.Background(), "u1", "header-token", &wiseDomain.CmdCtrlOrderPortRequest{
		Serial: "S1", OrderAct: wiseDomain.OrderActStop,
	})
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeNotBound, appErr.Code)
	assert.False(t, called, "绑定已删除时不应复用旧 session 控制设备")
}
