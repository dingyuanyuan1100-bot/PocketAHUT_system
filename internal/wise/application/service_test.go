package application

import (
	"context"
	"fmt"
	"testing"
	"time"

	wiseDomain "github.com/domye/campus/internal/wise/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------- 测试替身 ----------

type stubWiseGateway struct {
	loginFunc       func(ctx context.Context, portalURL, token string) (map[string]string, error)
	scanPosFunc     func(ctx context.Context, portalURL string, cookies map[string]string) (*wiseDomain.ScanPosResponse, error)
	getQuoteFunc    func(ctx context.Context, siteID, posMode, num int, cookies map[string]string) (*wiseDomain.QuoteResponse, error)
	selectPurseFunc func(ctx context.Context, siteID, purseNum int, cookies map[string]string) (*wiseDomain.PurseInfo, error)
	startOrderFunc     func(ctx context.Context, req *wiseDomain.StartOrderRequest, cookies map[string]string) (*wiseDomain.StartOrderResponse, error)
	cmdCtrlOrderPortFunc func(ctx context.Context, req *wiseDomain.CmdCtrlOrderPortRequest, cookies map[string]string) error
	queryOrderListFunc func(ctx context.Context, cookies map[string]string) ([]wiseDomain.OrderListResponse, error)
}

func (g *stubWiseGateway) Login(ctx context.Context, portalURL, token string) (map[string]string, error) {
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
	resp, err := g.startOrderFunc(ctx, req, cookies); return resp, err
}
func (g *stubWiseGateway) CmdCtrlOrderPort(ctx context.Context, req *wiseDomain.CmdCtrlOrderPortRequest, cookies map[string]string) error {
	return g.cmdCtrlOrderPortFunc(ctx, req, cookies)
}
func (g *stubWiseGateway) QueryOrderList(ctx context.Context, cookies map[string]string) ([]wiseDomain.OrderListResponse, error) {
	return g.queryOrderListFunc(ctx, cookies)
}

var _ WiseGateway = (*stubWiseGateway)(nil)

type stubSessionCache struct {
	data map[string]map[string]string
}

func newStubSessionCache() *stubSessionCache {
	return &stubSessionCache{data: make(map[string]map[string]string)}
}

func (c *stubSessionCache) GetSession(_ context.Context, key string) (map[string]string, error) {
	v, ok := c.data[key]
	if !ok {
		return nil, nil
	}
	return v, nil
}

func (c *stubSessionCache) SetSession(_ context.Context, key string, cookies map[string]string, _ time.Duration) error {
	c.data[key] = cookies
	return nil
}

func (c *stubSessionCache) DelSession(_ context.Context, key string) error {
	delete(c.data, key)
	return nil
}

// ---------- ScanDevice ----------

func TestScanDeviceSuccess(t *testing.T) {
	gw := &stubWiseGateway{
		loginFunc: func(_ context.Context, _, _ string) (map[string]string, error) {
			return map[string]string{"userToken": "mock"}, nil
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
	svc := NewService(gw, cache)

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

	// 验证 Redis 缓存
	assert.Len(t, cache.data, 1)
}

func TestScanDeviceCachedSession(t *testing.T) {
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
	svc := NewService(gw, cache)

	// 预填缓存
	cache.data[tokenCacheKey("cached-token")] = map[string]string{"userToken": "cached"}

	result, appErr := svc.ScanDevice(context.Background(), "cached-token", "https://88wise.com/am/test")
	require.Nil(t, appErr)
	require.NotNil(t, result)
	assert.Equal(t, "test", result.SiteName)
}

func TestScanDeviceLoginFailure(t *testing.T) {
	gw := &stubWiseGateway{
		loginFunc: func(_ context.Context, _, _ string) (map[string]string, error) {
			return nil, fmt.Errorf("CAS login failed")
		},
	}
	cache := newStubSessionCache()
	svc := NewService(gw, cache)

	result, appErr := svc.ScanDevice(context.Background(), "token", "https://88wise.com/am/test")
	assert.NotNil(t, appErr)
	assert.Nil(t, result)
	assert.Nil(t, result)
}

// ---------- GetBalance ----------

func TestGetBalanceSuccess(t *testing.T) {
	gw := &stubWiseGateway{
		loginFunc: func(_ context.Context, _, _ string) (map[string]string, error) {
			return map[string]string{"userToken": "mock"}, nil
		},
		selectPurseFunc: func(_ context.Context, siteID, purseNum int, _ map[string]string) (*wiseDomain.PurseInfo, error) {
			assert.Equal(t, 267, siteID)
			assert.Equal(t, 2843, purseNum)
			return &wiseDomain.PurseInfo{
				Num:    2843,
				Name:   "一卡通",
				Balance: 100.5,
				Subsidy:  50.0,
				State:    wiseDomain.TypeInfo{Name: "正常"},
			}, nil
		},
	}
	cache := newStubSessionCache()
	svc := NewService(gw, cache)

	result, appErr := svc.GetBalance(context.Background(), "token", "https://88wise.com/am/test", "ykt")
	require.Nil(t, appErr)
	assert.Equal(t, 2843, result.PurseNum)
	assert.Equal(t, "一卡通", result.Name)
	assert.Equal(t, 100.5, result.Balance)
}

// ---------- Pay ----------

func TestPaySuccess(t *testing.T) {
	gw := &stubWiseGateway{
		loginFunc: func(_ context.Context, _, _ string) (map[string]string, error) {
			return map[string]string{"userToken": "mock"}, nil
		},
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
			return nil, nil
		},
	}
	cache := newStubSessionCache()
	svc := NewService(gw, cache)

	result, appErr := svc.Pay(context.Background(), "token", &PayRequest{PortalURL: "https://88wise.com/am/test", PosID: 123, OptionIndex: 0})
	assert.Nil(t, appErr)
}

func TestPayInvalidOption(t *testing.T) {
	gw := &stubWiseGateway{
		loginFunc: func(_ context.Context, _, _ string) (map[string]string, error) {
			return map[string]string{"userToken": "mock"}, nil
		},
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
	svc := NewService(gw, cache)

	result, appErr := svc.Pay(context.Background(), "token", &PayRequest{PortalURL: "https://88wise.com/am/test", PosID: 123, OptionIndex: 99})
	assert.NotNil(t, appErr)
	assert.Nil(t, result)
}

func TestPayAlipayType(t *testing.T) {
	gw := &stubWiseGateway{
		loginFunc: func(_ context.Context, _, _ string) (map[string]string, error) {
			return map[string]string{"userToken": "mock"}, nil
		},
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
			return nil, nil
		},
	}
	cache := newStubSessionCache()
	svc := NewService(gw, cache)

	result, appErr := svc.Pay(context.Background(), "token", &PayRequest{PortalURL: "https://88wise.com/am/test", PosID: 123, OptionIndex: 0, PayType: "alipay"})
	assert.Nil(t, appErr)
}

// ---------- TodayOrders ----------

func TestTodayOrdersSuccess(t *testing.T) {
	gw := &stubWiseGateway{
		loginFunc: func(_ context.Context, _, _ string) (map[string]string, error) {
			return map[string]string{"userToken": "mock"}, nil
		},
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
	svc := NewService(gw, cache)

	result, appErr := svc.TodayOrders(context.Background(), "token", "https://88wise.com/am/test")
	require.Nil(t, appErr)
	require.Len(t, result, 1)
	assert.Equal(t, "S001", result[0].Serial)
	assert.Equal(t, "洗浴", result[0].SceneName)
	assert.Equal(t, "1 J1-401", result[0].PosName)
	assert.Equal(t, 5.0, result[0].Prepay)
	assert.Equal(t, 4.5, result[0].ActualPay)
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
