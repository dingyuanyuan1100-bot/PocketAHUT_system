package application

import (
	"context"
	"fmt"
	"testing"

	wiseDomain "github.com/domye/campus/internal/wise/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------- 测试替身 ----------

type stubWiseGateway struct {
	loginByCASFunc  func(ctx context.Context, username, password string) (string, error)
	loginFunc       func(ctx context.Context, portalURL, token string) (map[string]string, error)
	scanPosFunc     func(ctx context.Context, portalURL string, cookies map[string]string) (*wiseDomain.ScanPosResponse, error)
	getQuoteFunc    func(ctx context.Context, siteID, posMode, num int, cookies map[string]string) (*wiseDomain.QuoteResponse, error)
	selectPurseFunc func(ctx context.Context, siteID, purseNum int, cookies map[string]string) (*wiseDomain.PurseInfo, error)
	startOrderFunc  func(ctx context.Context, req *wiseDomain.StartOrderRequest, cookies map[string]string) error
	queryOrderListFunc func(ctx context.Context, cookies map[string]string) ([]wiseDomain.OrderListResponse, error)
	cmdQueryOrderListFunc func(ctx context.Context, posID int, cookies map[string]string) error
}

func (g *stubWiseGateway) LoginByCAS(ctx context.Context, username, password string) (string, error) {
	return g.loginByCASFunc(ctx, username, password)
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
func (g *stubWiseGateway) StartOrder(ctx context.Context, req *wiseDomain.StartOrderRequest, cookies map[string]string) error {
	return g.startOrderFunc(ctx, req, cookies)
}
func (g *stubWiseGateway) QueryOrderList(ctx context.Context, cookies map[string]string) ([]wiseDomain.OrderListResponse, error) {
	return g.queryOrderListFunc(ctx, cookies)
}
func (g *stubWiseGateway) CmdQueryOrderList(ctx context.Context, posID int, cookies map[string]string) error {
	return g.cmdQueryOrderListFunc(ctx, posID, cookies)
}

var _ WiseGateway = (*stubWiseGateway)(nil)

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
					{Index: 2, Qty: 3, Price: 5, Active: false}, // 未激活，应过滤
				},
			}, nil
		},
	}
	svc := NewService(gw, nil)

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
	require.Len(t, result.Options, 2) // Active=false 的被过滤
	assert.Equal(t, 1.0, result.Options[0].Price)
	assert.Equal(t, 3.0, result.Options[1].Price)
}

func TestScanDeviceScanPosFail(t *testing.T) {
	gw := &stubWiseGateway{
		loginFunc: func(_ context.Context, _, _ string) (map[string]string, error) {
			return map[string]string{"userToken": "mock"}, nil
		},
		scanPosFunc: func(_ context.Context, _ string, _ map[string]string) (*wiseDomain.ScanPosResponse, error) {
			return nil, fmt.Errorf("设备不存在")
		},
	}
	svc := NewService(gw, nil)

	result, appErr := svc.ScanDevice(context.Background(), "test-token", "https://88wise.com/am/bad")
	assert.NotNil(t, appErr)
	assert.Nil(t, result)
	assert.Contains(t, appErr.Message, "识别设备失败")
}

func TestScanDeviceGetQuoteFail(t *testing.T) {
	gw := &stubWiseGateway{
		loginFunc: func(_ context.Context, _, _ string) (map[string]string, error) {
			return map[string]string{"userToken": "mock"}, nil
		},
		scanPosFunc: func(_ context.Context, _ string, _ map[string]string) (*wiseDomain.ScanPosResponse, error) {
			return &wiseDomain.ScanPosResponse{
				Site: wiseDomain.SiteInfo{ID: 267},
				Pos:  wiseDomain.PosInfo{ID: 1, Mode: wiseDomain.PosMode{ID: 1001}},
			}, nil
		},
		getQuoteFunc: func(_ context.Context, _, _, _ int, _ map[string]string) (*wiseDomain.QuoteResponse, error) {
			return nil, fmt.Errorf("计费模板不存在")
		},
	}
	svc := NewService(gw, nil)

	result, appErr := svc.ScanDevice(context.Background(), "test-token", "https://88wise.com/am/test")
	assert.NotNil(t, appErr)
	assert.Nil(t, result)
	assert.Contains(t, appErr.Message, "获取计费模板失败")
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
				SiteID: 267, Num: 2843, Name: "李子豪",
				Balance: 9.72, Subsidy: 0, BalanceLocked: 0,
				State: wiseDomain.TypeInfo{ID: 0, Name: "正常"},
			}, nil
		},
	}
	svc := NewService(gw, nil)

	result, appErr := svc.GetBalance(context.Background(), "test-token", 267, 2843)
	require.Nil(t, appErr)
	require.NotNil(t, result)
	assert.Equal(t, 2843, result.PurseNum)
	assert.Equal(t, "李子豪", result.Name)
	assert.Equal(t, 9.72, result.Balance)
	assert.Equal(t, "正常", result.StateName)
}

func TestGetBalanceUpstreamFail(t *testing.T) {
	gw := &stubWiseGateway{
		loginFunc: func(_ context.Context, _, _ string) (map[string]string, error) {
			return map[string]string{"userToken": "mock"}, nil
		},
		selectPurseFunc: func(_ context.Context, _, _ int, _ map[string]string) (*wiseDomain.PurseInfo, error) {
			return nil, fmt.Errorf("upstream timeout")
		},
	}
	svc := NewService(gw, nil)

	result, appErr := svc.GetBalance(context.Background(), "test-token", 267, 2843)
	assert.NotNil(t, appErr)
	assert.Nil(t, result)
	assert.Contains(t, appErr.Message, "获取余额失败")
}

func TestGetBalancePurseError(t *testing.T) {
	gw := &stubWiseGateway{
		loginFunc: func(_ context.Context, _, _ string) (map[string]string, error) {
			return map[string]string{"userToken": "mock"}, nil
		},
		selectPurseFunc: func(_ context.Context, _, _ int, _ map[string]string) (*wiseDomain.PurseInfo, error) {
			return nil, &wiseDomain.WiseAPIError{Code: 1, Msg: "钱包不存在"}
		},
	}
	svc := NewService(gw, nil)

	result, appErr := svc.GetBalance(context.Background(), "test-token", 267, 2843)
	assert.NotNil(t, appErr)
	assert.Nil(t, result)
	assert.Contains(t, appErr.Message, "获取余额失败")
}

// ---------- Pay ----------

func TestPaySuccess(t *testing.T) {
	gw := &stubWiseGateway{
		loginFunc: func(_ context.Context, _, _ string) (map[string]string, error) {
			return map[string]string{"userToken": "mock"}, nil
		},
		startOrderFunc: func(_ context.Context, req *wiseDomain.StartOrderRequest, _ map[string]string) error {
			assert.Equal(t, 163315, req.Pos.ID)
			assert.Equal(t, 10, req.Type) // 一卡通
			return nil
		},
	}
	svc := NewService(gw, nil)

	appErr := svc.Pay(context.Background(), "test-token", &PayRequest{PosID: 163315, OptionIndex: 0})
	assert.Nil(t, appErr)
}

func TestPayInsufficientBalance(t *testing.T) {
	gw := &stubWiseGateway{
		loginFunc: func(_ context.Context, _, _ string) (map[string]string, error) {
			return map[string]string{"userToken": "mock"}, nil
		},
		startOrderFunc: func(_ context.Context, _ *wiseDomain.StartOrderRequest, _ map[string]string) error {
			return &wiseDomain.WiseAPIError{Code: 1, Msg: "一卡通账户余额不足"}
		},
	}
	svc := NewService(gw, nil)

	appErr := svc.Pay(context.Background(), "test-token", &PayRequest{PosID: 163315, OptionIndex: 0})
	require.NotNil(t, appErr)
	assert.Contains(t, appErr.Message, "一卡通账户余额不足")
}

func TestPayNetworkError(t *testing.T) {
	gw := &stubWiseGateway{
		loginFunc: func(_ context.Context, _, _ string) (map[string]string, error) {
			return map[string]string{"userToken": "mock"}, nil
		},
		startOrderFunc: func(_ context.Context, _ *wiseDomain.StartOrderRequest, _ map[string]string) error {
			return fmt.Errorf("connection refused")
		},
	}
	svc := NewService(gw, nil)

	appErr := svc.Pay(context.Background(), "test-token", &PayRequest{PosID: 163315, OptionIndex: 0})
	require.NotNil(t, appErr)
	assert.Contains(t, appErr.Message, "发起支付失败")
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
					Serial:     "2026083014152002267947142074",
					CreateDate: "2026-08-30T14:15:20+08:00",
					Scene:      wiseDomain.TypeInfo{ID: 1, Name: "洗浴"},
					Pos:        wiseDomain.OrderPos{ID: 163315, Name: "17104 J1-401"},
					Prepay:     1,
					ActualPay:  0,
					State:      wiseDomain.TypeInfo{ID: 0, Name: "已完成"},
				},
			}, nil
		},
	}
	svc := NewService(gw, nil)

	result, appErr := svc.TodayOrders(context.Background(), "test-token")
	require.Nil(t, appErr)
	require.Len(t, result, 1)
	assert.Equal(t, "2026083014152002267947142074", result[0].Serial)
	assert.Equal(t, "洗浴", result[0].SceneName)
	assert.Equal(t, 1.0, result[0].Prepay)
	assert.Equal(t, "已完成", result[0].StateName)
}

func TestTodayOrdersEmpty(t *testing.T) {
	gw := &stubWiseGateway{
		loginFunc: func(_ context.Context, _, _ string) (map[string]string, error) {
			return map[string]string{"userToken": "mock"}, nil
		},
		queryOrderListFunc: func(_ context.Context, _ map[string]string) ([]wiseDomain.OrderListResponse, error) {
			return []wiseDomain.OrderListResponse{}, nil
		},
	}
	svc := NewService(gw, nil)

	result, appErr := svc.TodayOrders(context.Background(), "test-token")
	require.Nil(t, appErr)
	assert.Empty(t, result)
}

func TestTodayOrdersFail(t *testing.T) {
	gw := &stubWiseGateway{
		loginFunc: func(_ context.Context, _, _ string) (map[string]string, error) {
			return map[string]string{"userToken": "mock"}, nil
		},
		queryOrderListFunc: func(_ context.Context, _ map[string]string) ([]wiseDomain.OrderListResponse, error) {
			return nil, fmt.Errorf("upstream timeout")
		},
	}
	svc := NewService(gw, nil)

	result, appErr := svc.TodayOrders(context.Background(), "test-token")
	assert.NotNil(t, appErr)
	assert.Nil(t, result)
	assert.Contains(t, appErr.Message, "查询订单失败")
}
