package application

import (
	"github.com/domye/campus/pkg/dbutil"
	"context"
	"errors"
	"testing"
	"time"

	elecDomain "github.com/domye/campus/internal/electricity/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/operationoutcome"
	dormDB "github.com/domye/campus/storage/database/dorm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testUserID 测试用用户 ID。
const testUserID = 42

// ---------- 测试替身 ----------

// stubChargeGateway 可编程的电费网关替身，覆盖下单/订单查询路径。
type stubChargeGateway struct {
	roomInfo    *elecDomain.ElectricityRoomInfo
	roomInfoErr error
	orderNo     string
	orderErr    error
	payURL      string
	payURLErr   error
	state       string
	stateErr    error
	detail      *elecDomain.PayHistoryDetailData
	detailErr   error
}

func (g *stubChargeGateway) ElectricityRequest(ctx context.Context, userID int, method, path string, body map[string]string, result any) error {
	return nil
}
func (g *stubChargeGateway) GetRoomChargeInfo(ctx context.Context, userID int, xiaoqu, ldID, roomNo, etype string) (*elecDomain.ElectricityRoomInfo, error) {
	return g.roomInfo, g.roomInfoErr
}
func (g *stubChargeGateway) CreateIMSOrder(ctx context.Context, userID int, amt float64, xiaoqu, roomID string) (string, error) {
	return g.orderNo, g.orderErr
}
func (g *stubChargeGateway) GetWeChatPayURL(ctx context.Context, userID int, orderNo string) (string, error) {
	return g.payURL, g.payURLErr
}
func (g *stubChargeGateway) GetChargeOrderStatus(ctx context.Context, userID int, orderNo string) (string, error) {
	return g.state, g.stateErr
}
func (g *stubChargeGateway) GetChargeOrderDetail(ctx context.Context, userID int, orderNo string) (*elecDomain.PayHistoryDetailData, error) {
	return g.detail, g.detailErr
}

var _ Gateway = (*stubChargeGateway)(nil)

// stubBalanceGateway 可编程余额查询网关替身，覆盖余额错误分支。
type stubBalanceGateway struct {
	reqFunc func(ctx context.Context, userID int, method, path string, body map[string]string, result any) error
}

func (g *stubBalanceGateway) ElectricityRequest(ctx context.Context, userID int, method, path string, body map[string]string, result any) error {
	return g.reqFunc(ctx, userID, method, path, body, result)
}
func (g *stubBalanceGateway) GetRoomChargeInfo(ctx context.Context, userID int, xiaoqu, ldID, roomNo, etype string) (*elecDomain.ElectricityRoomInfo, error) {
	return nil, nil
}
func (g *stubBalanceGateway) CreateIMSOrder(ctx context.Context, userID int, amt float64, xiaoqu, roomID string) (string, error) {
	return "", nil
}
func (g *stubBalanceGateway) GetWeChatPayURL(ctx context.Context, userID int, orderNo string) (string, error) {
	return "", nil
}
func (g *stubBalanceGateway) GetChargeOrderStatus(ctx context.Context, userID int, orderNo string) (string, error) {
	return "", nil
}
func (g *stubBalanceGateway) GetChargeOrderDetail(ctx context.Context, userID int, orderNo string) (*elecDomain.PayHistoryDetailData, error) {
	return nil, nil
}

var _ Gateway = (*stubBalanceGateway)(nil)

// newChargeService 构造被测 Service（注入短超时，避免拖慢测试）。
func newChargeService(gateway Gateway) *Service {
	return &Service{
		client:       gateway,
		dormRepo:     &stubDormRepo{},
		queryTimeout: 500 * time.Millisecond,
	}
}

// ---------- mapChargeType ----------

// TestMapChargeType 充值类型到平台 etype 的映射。
func TestMapChargeType(t *testing.T) {
	for name, tc := range map[string]struct {
		in   string
		want string
		ok   bool
	}{
		"room":    {in: "room", want: "", ok: true},
		"empty":   {in: "", want: "", ok: true},
		"air":     {in: "air", want: "K", ok: true},
		"unknown": {in: "xxx", want: "", ok: false},
	} {
		t.Run(name, func(t *testing.T) {
			got, ok := mapChargeType(tc.in)
			assert.Equal(t, tc.want, got)
			assert.Equal(t, tc.ok, ok)
		})
	}
}

// ---------- CreateChargeOrder ----------

// TestCreateChargeOrderSuccess 创建订单成功并返回支付链接。
func TestCreateChargeOrderSuccess(t *testing.T) {
	gateway := &stubChargeGateway{
		roomInfo: &elecDomain.ElectricityRoomInfo{RoomID: "room-1"},
		orderNo:  "ORD-001",
		payURL:   "weixin://wxpay/bizpayurl?pr=abc",
	}
	svc := newChargeService(gateway)
	svc.dormRepo = &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}}

	result, appErr := svc.CreateChargeOrder(context.Background(), 1, 100, "air")
	require.Nil(t, appErr)
	require.NotNil(t, result)
	assert.Equal(t, "ORD-001", result.OrderNo)
	assert.Equal(t, "weixin://wxpay/bizpayurl?pr=abc", result.WeChatPayURL)
	assert.Equal(t, 100.0, result.Amount)
}

// TestCreateChargeOrderInvalidAmount 金额校验：≤0、超上限、超过两位小数。
func TestCreateChargeOrderInvalidAmount(t *testing.T) {
	svc := newChargeService(&stubChargeGateway{})
	svc.dormRepo = &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}}

	for _, amt := range []float64{0, -5, 501, 100.001} {
		result, appErr := svc.CreateChargeOrder(context.Background(), 1, amt, "room")
		require.Nil(t, result, "金额 %v 应被拒绝", amt)
		require.NotNil(t, appErr)
		assert.Equal(t, apperror.ErrCodeInvalidParam, appErr.Code)
	}
}

// TestCreateChargeOrderInvalidType 非法充值类型被拒绝。
func TestCreateChargeOrderInvalidType(t *testing.T) {
	svc := newChargeService(&stubChargeGateway{})
	svc.dormRepo = &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}}

	result, appErr := svc.CreateChargeOrder(context.Background(), 1, 100, "unknown")
	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeInvalidParam, appErr.Code)
}

// TestCreateChargeOrderNotBound 未绑定时返回未绑定错误。
func TestCreateChargeOrderNotBound(t *testing.T) {
	svc := newChargeService(&stubChargeGateway{})
	svc.dormRepo = &stubDormRepo{err: dbutil.ErrNotFound}

	result, appErr := svc.CreateChargeOrder(context.Background(), 1, 100, "room")
	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeNotBound, appErr.Code)
}

// TestCreateChargeOrderDBError 查询绑定本身失败时返回 DBError，不得误报「请先绑定宿舍」。
func TestCreateChargeOrderDBError(t *testing.T) {
	svc := newChargeService(&stubChargeGateway{})
	svc.dormRepo = &stubDormRepo{err: errors.New("db down")}

	result, appErr := svc.CreateChargeOrder(context.Background(), 1, 100, "room")
	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeDBError, appErr.Code)
}

// TestCreateChargeOrderInvalidRoom 房间号非 3 位时拒绝。
func TestCreateChargeOrderInvalidRoom(t *testing.T) {
	svc := newChargeService(&stubChargeGateway{})
	svc.dormRepo = &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "30"}}

	result, appErr := svc.CreateChargeOrder(context.Background(), 1, 100, "room")
	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeInvalidParam, appErr.Code)
}

// TestCreateChargeOrderRoomInfoError 查询房间信息失败/为空时返回上游错误。
func TestCreateChargeOrderRoomInfoError(t *testing.T) {
	svc := newChargeService(&stubChargeGateway{roomInfoErr: errors.New("upstream down")})
	svc.dormRepo = &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}}

	result, appErr := svc.CreateChargeOrder(context.Background(), 1, 100, "room")
	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)

	// 房间信息为空 RoomID 同样报上游错误
	svc.client = &stubChargeGateway{roomInfo: &elecDomain.ElectricityRoomInfo{}}
	result, appErr = svc.CreateChargeOrder(context.Background(), 1, 100, "room")
	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
}

// TestCreateChargeOrderCreateFail 创建订单失败返回上游错误。
func TestCreateChargeOrderCreateFail(t *testing.T) {
	gateway := &stubChargeGateway{roomInfo: &elecDomain.ElectricityRoomInfo{RoomID: "room-1"}, orderErr: errors.New("create fail")}
	svc := newChargeService(gateway)
	svc.dormRepo = &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}}

	result, appErr := svc.CreateChargeOrder(context.Background(), 1, 100, "room")
	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
}

// TestCreateChargeOrderPayURLError 获取支付链接失败返回上游错误。
func TestCreateChargeOrderEffectUnknown(t *testing.T) {
	gateway := &stubChargeGateway{
		roomInfo: &elecDomain.ElectricityRoomInfo{RoomID: "room-1"},
		orderErr: operationoutcome.MarkEffectUnknown(errors.New("response lost after dispatch")),
	}
	svc := newChargeService(gateway)
	svc.dormRepo = &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}}

	result, appErr := svc.CreateChargeOrder(context.Background(), 1, 100, "room")

	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamEffectUnknown, appErr.Code)
	assert.Equal(t, 502, appErr.HTTPStatus)
	assert.Contains(t, appErr.Message, "勿直接重复提交")
}

func TestCreateChargeOrderPayURLError(t *testing.T) {
	gateway := &stubChargeGateway{
		roomInfo:  &elecDomain.ElectricityRoomInfo{RoomID: "room-1"},
		orderNo:   "ORD-001",
		payURLErr: errors.New("pay url fail"),
	}
	svc := newChargeService(gateway)
	svc.dormRepo = &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}}

	result, appErr := svc.CreateChargeOrder(context.Background(), 1, 100, "room")
	require.NotNil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, "ORD-001", result.OrderNo)
	assert.Equal(t, 100.0, result.Amount)
	assert.Empty(t, result.WeChatPayURL)
	assert.Equal(t, apperror.ErrCodeUpstreamPartialResult, appErr.Code)
	assert.Equal(t, 502, appErr.HTTPStatus)
	assert.Contains(t, appErr.Message, "勿重新创建订单")
}

// ---------- GetChargeOrderStatus ----------

// TestGetChargeOrderStatusSuccess 状态 S 视为已支付，W 视为未支付。
func TestGetChargeOrderStatusSuccess(t *testing.T) {
	svc := newChargeService(&stubChargeGateway{state: "S"})
	status, appErr := svc.GetChargeOrderStatus(context.Background(), testUserID, "ORD-001")
	require.Nil(t, appErr)
	require.NotNil(t, status)
	assert.Equal(t, "S", status.TradeState)
	assert.True(t, status.Paid)

	svc.client = &stubChargeGateway{state: "W"}
	status, appErr = svc.GetChargeOrderStatus(context.Background(), testUserID, "ORD-001")
	require.Nil(t, appErr)
	require.NotNil(t, status)
	assert.False(t, status.Paid)
}

// TestGetChargeOrderStatusEmptyOrder 空订单号被拒绝。
func TestGetChargeOrderStatusEmptyOrder(t *testing.T) {
	svc := newChargeService(&stubChargeGateway{})
	result, appErr := svc.GetChargeOrderStatus(context.Background(), testUserID, "")
	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeInvalidParam, appErr.Code)
}

// TestGetChargeOrderStatusError 查询失败返回上游错误。
func TestGetChargeOrderStatusError(t *testing.T) {
	svc := newChargeService(&stubChargeGateway{stateErr: errors.New("upstream down")})
	result, appErr := svc.GetChargeOrderStatus(context.Background(), testUserID, "ORD-001")
	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
}

// ---------- GetChargeOrderDetail ----------

// TestGetChargeOrderDetailSuccess 有交易单号视为已支付。
func TestGetChargeOrderDetailSuccess(t *testing.T) {
	svc := newChargeService(&stubChargeGateway{detail: &elecDomain.PayHistoryDetailData{TranNo: "T-1", TranAmt: 100, PayWayName: "微信"}})
	detail, appErr := svc.GetChargeOrderDetail(context.Background(), testUserID, "ORD-001")
	require.Nil(t, appErr)
	require.NotNil(t, detail)
	assert.Equal(t, "T-1", detail.TranNo)
	assert.True(t, detail.Paid)

	svc.client = &stubChargeGateway{detail: &elecDomain.PayHistoryDetailData{}}
	detail, appErr = svc.GetChargeOrderDetail(context.Background(), testUserID, "ORD-001")
	require.Nil(t, appErr)
	require.NotNil(t, detail)
	assert.False(t, detail.Paid)
}

// TestGetChargeOrderDetailEmptyOrder 空订单号被拒绝。
func TestGetChargeOrderDetailEmptyOrder(t *testing.T) {
	svc := newChargeService(&stubChargeGateway{})
	result, appErr := svc.GetChargeOrderDetail(context.Background(), testUserID, "")
	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeInvalidParam, appErr.Code)
}

// TestGetChargeOrderDetailError 查询失败返回上游错误。
func TestGetChargeOrderDetailError(t *testing.T) {
	svc := newChargeService(&stubChargeGateway{detailErr: errors.New("upstream down")})
	result, appErr := svc.GetChargeOrderDetail(context.Background(), testUserID, "ORD-001")
	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
}

// ---------- GetBalanceByUser 错误分支 ----------

// TestGetBalanceByUserUpstreamCode 上游返回非零 Code 时返回上游错误。
func TestGetBalanceByUserUpstreamCode(t *testing.T) {
	gateway := &stubBalanceGateway{reqFunc: func(ctx context.Context, userID int, method, path string, body map[string]string, result any) error {
		if r, ok := result.(*elecDomain.ElectricityBalanceResponse); ok {
			r.Code = 500
			r.Msg = "服务器繁忙"
		}
		return nil
	}}
	svc := newChargeService(gateway)
	svc.dormRepo = &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "x", LdID: "l", RoomNo: "301"}}

	result, appErr := svc.GetBalanceByUser(context.Background(), 1)
	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
}

// TestGetBalanceByUserNilData 上游返回空数据时返回上游错误。
func TestGetBalanceByUserNilData(t *testing.T) {
	gateway := &stubBalanceGateway{reqFunc: func(ctx context.Context, userID int, method, path string, body map[string]string, result any) error {
		if r, ok := result.(*elecDomain.ElectricityBalanceResponse); ok {
			r.Code = 0
		}
		return nil
	}}
	svc := newChargeService(gateway)
	svc.dormRepo = &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "x", LdID: "l", RoomNo: "301"}}

	result, appErr := svc.GetBalanceByUser(context.Background(), 1)
	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
}

// TestGetBalanceByUserRequestError 上游请求报错时返回上游错误。
func TestGetBalanceByUserRequestError(t *testing.T) {
	gateway := &stubBalanceGateway{reqFunc: func(ctx context.Context, userID int, method, path string, body map[string]string, result any) error {
		return errors.New("upstream down")
	}}
	svc := newChargeService(gateway)
	svc.dormRepo = &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "x", LdID: "l", RoomNo: "301"}}

	result, appErr := svc.GetBalanceByUser(context.Background(), 1)
	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
}

// ---------- runBalanceQuery ----------

// TestRunBalanceQueryPanic 查询 panic 被恢复为内部错误。
func TestRunBalanceQueryPanic(t *testing.T) {
	result := runBalanceQuery(func() (float64, *apperror.AppError) {
		panic("boom")
	})
	assert.Equal(t, 0.0, result.value)
	require.NotNil(t, result.err)
	assert.Equal(t, apperror.ErrCodeInternal, result.err.Code)
}
