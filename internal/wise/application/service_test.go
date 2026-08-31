package application

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	wiseDomain "github.com/domye/campus/internal/wise/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
	resp, err := g.startOrderFunc(ctx, req, cookies)
	return resp, err
}
func (g *stubWiseGateway) CmdCtrlOrderPort(ctx context.Context, req *wiseDomain.CmdCtrlOrderPortRequest, cookies map[string]string) error {
	return g.cmdCtrlOrderPortFunc(ctx, req, cookies)
}
func (g *stubWiseGateway) QueryOrderList(ctx context.Context, cookies map[string]string) ([]wiseDomain.OrderListResponse, error) {
	return g.queryOrderListFunc(ctx, cookies)
}

var _ WiseGateway = (*stubWiseGateway)(nil)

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
				Site: wiseDomain.SiteInfo{ID: 267, Name: "安徽工业大学"},
				Pos: wiseDomain.PosInfo{
					ID:     163315,
					Name:   "J1-401",
					Num:    17104,
					Mode:   wiseDomain.PosMode{ID: 1001, Name: "单路控水"},
					Status: wiseDomain.PosStatus{Online: true},
				},
			}, nil
		},
		getQuoteFunc: func(_ context.Context, siteID, posMode, num int, _ map[string]string) (*wiseDomain.QuoteResponse, error) {
			assert.Equal(t, 267, siteID)
			assert.Equal(t, 1001, posMode)
			return &wiseDomain.QuoteResponse{
				Scene: wiseDomain.SceneInfo{ID: 1, Name: "洗浴"},
				Options: []wiseDomain.QuoteOption{
					{Index: 0, Qty: 1, Price: 1, Active: true},
					{Index: 1, Qty: 2, Price: 3, Active: true},
					{Index: 2, Qty: 3, Price: 5, Active: false},
				},
			}, nil
		},
	}
	cache := newStubSessionCache()
	svc := NewService(gw, cache, nil, nil)

	result, appErr := svc.ScanDevice(context.Background(), "test-token", "https://88wise.com/am/test?b=123&i=456")
	require.Nil(t, appErr)
	require.NotNil(t, result)

	assert.Equal(t, "安徽工业大学", result.SiteName)
	assert.Equal(t, 267, result.SiteID)
	assert.Equal(t, 163315, result.PosID)
	assert.Equal(t, "J1-401", result.PosName)
	assert.Equal(t, 17104, result.PosNum)
	assert.Equal(t, "单路控水", result.ModeName)
	assert.True(t, result.Online)
	assert.Equal(t, "洗浴", result.SceneName)
	require.Len(t, result.Options, 2)
	assert.Equal(t, 1.0, result.Options[0].Price)
	assert.Equal(t, 3.0, result.Options[1].Price)

	// 验证缓存了会话和 portal
	require.Len(t, cache.sessions, 1)
	assert.Equal(t, "https://88wise.com/am/test?b=123&i=456", cache.portals[tokenCacheKey("test-token")])
}

func TestScanDeviceReusesCachedSession(t *testing.T) {
	gw := &stubWiseGateway{
		scanPosFunc: func(_ context.Context, _ string, _ map[string]string) (*wiseDomain.ScanPosResponse, error) {
			return &wiseDomain.ScanPosResponse{
				Site: wiseDomain.SiteInfo{ID: 1, Name: "test"},
				Pos:  wiseDomain.PosInfo{Mode: wiseDomain.PosMode{ID: 1}},
			}, nil
		},
		getQuoteFunc: func(_ context.Context, _, _, _ int, _ map[string]string) (*wiseDomain.QuoteResponse, error) {
			return &wiseDomain.QuoteResponse{Scene: wiseDomain.SceneInfo{Name: "test"}}, nil
		},
	}
	cache := newStubSessionCache()
	svc := NewService(gw, cache, nil, nil)

	// 预填缓存会话，且未调用 login
	loginCalled := false
	gw.loginFunc = func(_ context.Context, _, _ string) (*wiseDomain.Session, error) {
		loginCalled = true
		return newSession(), nil
	}
	cache.sessions[tokenCacheKey("cached-token")] = newSession()

	result, appErr := svc.ScanDevice(context.Background(), "cached-token", "https://88wise.com/am/new")
	require.Nil(t, appErr)
	require.NotNil(t, result)
	assert.False(t, loginCalled, "有缓存会话时不应重新登录")
	// 换了设备，portal 应更新
	assert.Equal(t, "https://88wise.com/am/new", cache.portals[tokenCacheKey("cached-token")])
}

func TestScanDeviceLoginFailure(t *testing.T) {
	gw := &stubWiseGateway{
		loginFunc: func(_ context.Context, _, _ string) (*wiseDomain.Session, error) {
			return nil, fmt.Errorf("CAS login failed")
		},
	}
	cache := newStubSessionCache()
	svc := NewService(gw, cache, nil, nil)

	result, appErr := svc.ScanDevice(context.Background(), "token", "https://88wise.com/am/test")
	assert.NotNil(t, appErr)
	assert.Nil(t, result)
}

// ---------- GetBalance ----------

func TestGetBalanceSuccess(t *testing.T) {
	gw := &stubWiseGateway{
		selectPurseFunc: func(_ context.Context, siteID, purseNum int, _ map[string]string) (*wiseDomain.PurseInfo, error) {
			assert.Equal(t, 267, siteID)
			assert.Equal(t, 2843, purseNum)
			return &wiseDomain.PurseInfo{
				Num:     2843,
				Name:    "一卡通",
				Balance: 100.5,
				Subsidy: 50.0,
				State:   wiseDomain.TypeInfo{Name: "正常"},
			}, nil
		},
	}
	cache := newStubSessionCache()
	svc := NewService(gw, cache, nil, nil)
	cache.sessions[tokenCacheKey("token")] = newSession()

	result, appErr := svc.GetBalance(context.Background(), "token")
	require.Nil(t, appErr)
	assert.Equal(t, 2843, result.PurseNum)
	assert.Equal(t, "一卡通", result.Name)
	assert.Equal(t, 100.5, result.Balance)
}

func TestGetBalanceWithoutSession(t *testing.T) {
	gw := &stubWiseGateway{}
	cache := newStubSessionCache()
	svc := NewService(gw, cache, nil, nil)

	result, appErr := svc.GetBalance(context.Background(), "token")
	assert.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUnauthorized, appErr.Code)
	assert.Contains(t, appErr.Message, "请先扫码")
}

func TestGetBalanceAutoReloginWithCachedPortal(t *testing.T) {
	gw := &stubWiseGateway{
		loginFunc: func(_ context.Context, portalURL, _ string) (*wiseDomain.Session, error) {
			sess := newSession()
			sess.PortalURL = portalURL
			return sess, nil
		},
		selectPurseFunc: func(_ context.Context, _, _ int, _ map[string]string) (*wiseDomain.PurseInfo, error) {
			return &wiseDomain.PurseInfo{Num: 2843, Name: "一卡通", Balance: 1}, nil
		},
	}
	cache := newStubSessionCache()
	svc := NewService(gw, cache, nil, nil)

	// 会话已过期（无 session），仅残留 portal
	cache.portals[tokenCacheKey("token")] = "https://88wise.com/am/cached?b=9&i=8"

	result, appErr := svc.GetBalance(context.Background(), "token")
	require.Nil(t, appErr)
	assert.Equal(t, 1.0, result.Balance)
	// 重登录后重新缓存了会话
	assert.NotNil(t, cache.sessions[tokenCacheKey("token")])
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
	svc := NewService(gw, cache, nil, nil)
	cache.sessions[tokenCacheKey("token")] = newSession()

	result, appErr := svc.Pay(context.Background(), "token", &PayRequest{PosID: 123, OptionIndex: 0})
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
	svc := NewService(gw, cache, nil, nil)
	cache.sessions[tokenCacheKey("token")] = newSession()

	result, appErr := svc.Pay(context.Background(), "token", &PayRequest{PosID: 123, OptionIndex: 99})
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
			assert.Equal(t, 20, req.Type)
			return &wiseDomain.StartOrderResponse{Serial: "S002"}, nil
		},
	}
	cache := newStubSessionCache()
	svc := NewService(gw, cache, nil, nil)
	cache.sessions[tokenCacheKey("token")] = newSession()

	result, appErr := svc.Pay(context.Background(), "token", &PayRequest{PosID: 123, OptionIndex: 0, PayType: "alipay"})
	assert.Nil(t, appErr)
	assert.NotNil(t, result)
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
	svc := NewService(gw, cache, nil, nil)
	cache.sessions[tokenCacheKey("token")] = newSession()

	result, appErr := svc.TodayOrders(context.Background(), "token")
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
	svc := NewService(gw, cache, nil, nil)

	appErr := svc.CtrlOrderPort(context.Background(), "token", &wiseDomain.CmdCtrlOrderPortRequest{
		Serial: "S1", OrderAct: wiseDomain.OrderActStop,
	})
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUnauthorized, appErr.Code)
}

func TestCtrlOrderPortUpstreamError(t *testing.T) {
	gw := &stubWiseGateway{
		cmdCtrlOrderPortFunc: func(_ context.Context, _ *wiseDomain.CmdCtrlOrderPortRequest, _ map[string]string) error {
			return errors.New("upstream down")
		},
	}
	cache := newStubSessionCache()
	svc := NewService(gw, cache, nil, nil)
	cache.sessions[tokenCacheKey("token")] = newSession()

	appErr := svc.CtrlOrderPort(context.Background(), "token", &wiseDomain.CmdCtrlOrderPortRequest{
		Serial: "S1", OrderAct: wiseDomain.OrderActStop,
	})
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
}

// ---------- tokenCacheKey ----------

func TestTokenCacheKey(t *testing.T) {
	key1 := tokenCacheKey("token-a")
	key2 := tokenCacheKey("token-b")
	key3 := tokenCacheKey("token-a")

	assert.NotEqual(t, key1, key2, "不同 token 应产生不同 key")
	assert.Equal(t, key1, key3, "相同 token 应产生相同 key")
	assert.Len(t, key1, 64, "SHA-256 hex 长度应为 64")
}
