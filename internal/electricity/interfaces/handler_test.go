package interfaces

import (
	"github.com/domye/campus/pkg/dbutil"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/electricity/application"
	elecDomain "github.com/domye/campus/internal/electricity/domain"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/operationoutcome"
	"github.com/domye/campus/pkg/response"
	dormDB "github.com/domye/campus/storage/database/dorm"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestMain 初始化测试配置：路由注册时 Auth/APIRateLimit 会读取 config。
func TestMain(m *testing.M) {
	config.SetForTesting(config.Config{
		App:         config.AppConfig{ConfigVersion: "test", GinMode: gin.TestMode, LogDir: "./logs"},
		Auth:        config.AuthConfig{JWTSecret: "test-secret", AdminSecret: "test-admin"},
		Database:    config.DatabaseConfig{DSN: "test-dsn", SysPasswordEncryptKey: "test-key"},
		Dorm:        config.DormConfig{TaskID: "t"},
	})
	os.Exit(m.Run())
}

// ---------- 测试替身 ----------

// stubGateway 可编程的电费网关替身（并发安全：方法字段在请求前固定，请求期只读）。
type stubGateway struct {
	elecFunc  func(ctx context.Context, userID int, method, path string, body map[string]string, result any) error
	roomInfo  *elecDomain.ElectricityRoomInfo
	roomErr   error
	orderNo   string
	createErr error
	payURL    string
	payErr    error
	state     string
	stateErr  error
	detail    *elecDomain.PayHistoryDetailData
	detailErr error
}

func (g *stubGateway) ElectricityRequest(ctx context.Context, userID int, method, path string, body map[string]string, result any) error {
	return g.elecFunc(ctx, userID, method, path, body, result)
}
func (g *stubGateway) GetRoomChargeInfo(ctx context.Context, userID int, xiaoqu, ldID, roomNo, etype string) (*elecDomain.ElectricityRoomInfo, error) {
	return g.roomInfo, g.roomErr
}
func (g *stubGateway) CreateIMSOrder(ctx context.Context, userID int, amt float64, xiaoqu, roomID string) (string, error) {
	return g.orderNo, g.createErr
}
func (g *stubGateway) GetWeChatPayURL(ctx context.Context, userID int, orderNo string) (string, error) {
	return g.payURL, g.payErr
}
func (g *stubGateway) GetChargeOrderStatus(ctx context.Context, userID int, orderNo string) (string, error) {
	return g.state, g.stateErr
}
func (g *stubGateway) GetChargeOrderDetail(ctx context.Context, userID int, orderNo string) (*elecDomain.PayHistoryDetailData, error) {
	return g.detail, g.detailErr
}

var _ application.Gateway = (*stubGateway)(nil)

// stubDormRepo 可配置的宿舍绑定仓储替身。
type stubDormRepo struct {
	binding *dormDB.DormBinding
	err     error
}

func (s *stubDormRepo) GetDormBindingByUserID(ctx context.Context, userID int) (*dormDB.DormBinding, error) {
	return s.binding, s.err
}
func (s *stubDormRepo) UpsertDormBinding(ctx context.Context, b *dormDB.DormBinding) error {
	return nil
}
func (s *stubDormRepo) DeleteDormBinding(ctx context.Context, userID int) error { return nil }

var _ dormDB.DormRepoInterface = (*stubDormRepo)(nil)

// ---------- 测试辅助 ----------

// newGin 构造 gin 测试上下文与响应记录器，支持 JSON body 与路径参数。
func newGin(t *testing.T, method, target, body string, params gin.Params) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Params = params
	return c, w
}

// setUserID 模拟 Auth 中间件写入的用户 ID。
func setUserID(c *gin.Context, id string) {
	c.Set(middleware.ContextKeyUserID, id)
}

// decodeResp 解析统一响应结构。
func decodeResp(t *testing.T, w *httptest.ResponseRecorder) response.Response {
	t.Helper()
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	return resp
}

// newTestHandler 构造被测 Handler。
func newTestHandler(gw application.Gateway, repo *stubDormRepo) *Handler {
	return NewHandler(application.NewService(gw, repo))
}

// balanceOK 构造余额查询成功的网关：两个并发查询均返回 12.5 度。
func balanceOK() *stubGateway {
	return &stubGateway{elecFunc: func(ctx context.Context, userID int, method, path string, body map[string]string, result any) error {
		if r, ok := result.(*elecDomain.ElectricityBalanceResponse); ok {
			r.Code = 0
			r.Data = &elecDomain.ElectricityBalanceData{RemainAmp: 12.5}
		}
		return nil
	}}
}

// ---------- GetBalance ----------

// TestGetBalanceSuccess 成功路径：返回 200 + Success 结构。
func TestGetBalanceSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(balanceOK(), &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}})

	c, w := newGin(t, http.MethodGet, "/electricity/balance", "", nil)
	setUserID(c, "42")
	h.GetBalance(c)

	require.Equal(t, http.StatusOK, w.Code)
	resp := decodeResp(t, w)
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "success", resp.Message)
	require.NotNil(t, resp.Data)
}

// TestGetBalanceInvalidUserID 用户 ID 非数字时返回 400 + INVALID_USER_ID。
func TestGetBalanceInvalidUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(balanceOK(), &stubDormRepo{})

	c, w := newGin(t, http.MethodGet, "/electricity/balance", "", nil)
	setUserID(c, "not-a-number")
	h.GetBalance(c)

	require.Equal(t, http.StatusBadRequest, w.Code)
	resp := decodeResp(t, w)
	assert.Equal(t, "INVALID_USER_ID", resp.ErrorCode)
}

// TestGetBalanceNotBound 未绑定宿舍时返回 400 + NOT_BOUND。
func TestGetBalanceNotBound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(balanceOK(), &stubDormRepo{err: dbutil.ErrNotFound})

	c, w := newGin(t, http.MethodGet, "/electricity/balance", "", nil)
	setUserID(c, "42")
	h.GetBalance(c)

	require.Equal(t, http.StatusBadRequest, w.Code)
	resp := decodeResp(t, w)
	assert.Equal(t, "NOT_BOUND", resp.ErrorCode)
}

// TestGetBalanceUpstreamError 上游查询失败时返回 500 + UPSTREAM_ERROR。
func TestGetBalanceUpstreamError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	gw := &stubGateway{elecFunc: func(ctx context.Context, userID int, method, path string, body map[string]string, result any) error {
		return errors.New("upstream down")
	}}
	h := newTestHandler(gw, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}})

	c, w := newGin(t, http.MethodGet, "/electricity/balance", "", nil)
	setUserID(c, "42")
	h.GetBalance(c)

	require.Equal(t, http.StatusInternalServerError, w.Code)
	resp := decodeResp(t, w)
	assert.Equal(t, "UPSTREAM_ERROR", resp.ErrorCode)
}

// ---------- CreateChargeOrder ----------

// TestCreateChargeOrderSuccess 成功路径：返回订单号与支付链接。
func TestCreateChargeOrderSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	gw := &stubGateway{
		roomInfo: &elecDomain.ElectricityRoomInfo{RoomID: "room1"},
		orderNo:  "NO-001",
		payURL:   "weixin://wxpay/bizpayurl?pr=x",
	}
	h := newTestHandler(gw, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}})

	c, w := newGin(t, http.MethodPost, "/electricity/charge/orders", `{"amount":100,"type":"room"}`, nil)
	setUserID(c, "42")
	h.CreateChargeOrder(c)

	require.Equal(t, http.StatusOK, w.Code)
	resp := decodeResp(t, w)
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "success", resp.Message)
	require.NotNil(t, resp.Data)
}

// TestCreateChargeOrderInvalidUserID 用户 ID 非数字时返回 400 + INVALID_USER_ID。
func TestCreateChargeOrderInvalidUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubGateway{}, &stubDormRepo{})

	c, w := newGin(t, http.MethodPost, "/electricity/charge/orders", `{"amount":100}`, nil)
	setUserID(c, "not-a-number")
	h.CreateChargeOrder(c)

	require.Equal(t, http.StatusBadRequest, w.Code)
	resp := decodeResp(t, w)
	assert.Equal(t, "INVALID_USER_ID", resp.ErrorCode)
}

// TestCreateChargeOrderBindFail 请求体缺少必填 amount 时返回 400 + INVALID_PARAM。
func TestCreateChargeOrderBindFail(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubGateway{}, &stubDormRepo{})

	c, w := newGin(t, http.MethodPost, "/electricity/charge/orders", `{}`, nil)
	setUserID(c, "42")
	h.CreateChargeOrder(c)

	require.Equal(t, http.StatusBadRequest, w.Code)
	resp := decodeResp(t, w)
	assert.Equal(t, "INVALID_PARAM", resp.ErrorCode)
}

// TestCreateChargeOrderInvalidAmount 金额非法（0）时返回 400 + INVALID_PARAM。
func TestCreateChargeOrderInvalidAmount(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubGateway{}, &stubDormRepo{})

	c, w := newGin(t, http.MethodPost, "/electricity/charge/orders", `{"amount":0}`, nil)
	setUserID(c, "42")
	h.CreateChargeOrder(c)

	require.Equal(t, http.StatusBadRequest, w.Code)
	resp := decodeResp(t, w)
	assert.Equal(t, "INVALID_PARAM", resp.ErrorCode)
}

// TestCreateChargeOrderUpstreamError 创建订单失败时返回 500 + UPSTREAM_ERROR。
func TestCreateChargeOrderUpstreamError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	gw := &stubGateway{
		roomInfo:  &elecDomain.ElectricityRoomInfo{RoomID: "room1"},
		createErr: errors.New("upstream down"),
	}
	h := newTestHandler(gw, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}})

	c, w := newGin(t, http.MethodPost, "/electricity/charge/orders", `{"amount":100}`, nil)
	setUserID(c, "42")
	h.CreateChargeOrder(c)

	require.Equal(t, http.StatusInternalServerError, w.Code)
	resp := decodeResp(t, w)
	assert.Equal(t, "UPSTREAM_ERROR", resp.ErrorCode)
}

// TestCreateChargeOrderEffectUnknown dispatch 后结果不可判定时返回 502 + machine code。
func TestCreateChargeOrderEffectUnknown(t *testing.T) {
	gin.SetMode(gin.TestMode)
	gw := &stubGateway{
		roomInfo:  &elecDomain.ElectricityRoomInfo{RoomID: "room1"},
		createErr: operationoutcome.MarkEffectUnknown(errors.New("response lost")),
	}
	h := newTestHandler(gw, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}})

	c, w := newGin(t, http.MethodPost, "/electricity/charge/orders", `{"amount":100}`, nil)
	setUserID(c, "42")
	h.CreateChargeOrder(c)

	require.Equal(t, http.StatusBadGateway, w.Code)
	resp := decodeResp(t, w)
	assert.Equal(t, "UPSTREAM_EFFECT_UNKNOWN", resp.ErrorCode)
	assert.Contains(t, resp.Message, "勿直接重复提交")
}

// TestCreateChargeOrderPartialResult 已建单但支付链接失败时保留 orderNo 供 reconciliation。
func TestCreateChargeOrderPartialResult(t *testing.T) {
	gin.SetMode(gin.TestMode)
	gw := &stubGateway{
		roomInfo: &elecDomain.ElectricityRoomInfo{RoomID: "room1"},
		orderNo:  "ORD-PARTIAL",
		payErr:   errors.New("pay url unavailable"),
	}
	h := newTestHandler(gw, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}})

	c, w := newGin(t, http.MethodPost, "/electricity/charge/orders", `{"amount":88}`, nil)
	setUserID(c, "42")
	h.CreateChargeOrder(c)

	require.Equal(t, http.StatusBadGateway, w.Code)
	resp := decodeResp(t, w)
	assert.Equal(t, "UPSTREAM_PARTIAL_RESULT", resp.ErrorCode)
	data, ok := resp.Data.(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "ORD-PARTIAL", data["order_no"])
	assert.Equal(t, float64(88), data["amount"])
	assert.Contains(t, resp.Message, "勿重新创建订单")
}

// ---------- GetChargeOrderStatus ----------

// TestGetChargeOrderStatusSuccess 成功路径：返回订单状态。
func TestGetChargeOrderStatusSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubGateway{state: "S"}, &stubDormRepo{})

	c, w := newGin(t, http.MethodGet, "/electricity/charge/orders/NO-001", "", gin.Params{{Key: "orderNo", Value: "NO-001"}})
	setUserID(c, "42")
	h.GetChargeOrderStatus(c)

	require.Equal(t, http.StatusOK, w.Code)
	resp := decodeResp(t, w)
	assert.Equal(t, 200, resp.Code)
	require.NotNil(t, resp.Data)
}

// TestGetChargeOrderStatusInvalidOrderNo 空订单号返回 400 + INVALID_PARAM。
func TestGetChargeOrderStatusInvalidOrderNo(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubGateway{}, &stubDormRepo{})

	c, w := newGin(t, http.MethodGet, "/electricity/charge/orders/", "", nil)
	setUserID(c, "42")
	h.GetChargeOrderStatus(c)

	require.Equal(t, http.StatusBadRequest, w.Code)
	resp := decodeResp(t, w)
	assert.Equal(t, "INVALID_PARAM", resp.ErrorCode)
}

// TestGetChargeOrderStatusUpstreamError 上游查询失败返回 500 + UPSTREAM_ERROR。
func TestGetChargeOrderStatusUpstreamError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubGateway{stateErr: errors.New("upstream down")}, &stubDormRepo{})

	c, w := newGin(t, http.MethodGet, "/electricity/charge/orders/NO-001", "", gin.Params{{Key: "orderNo", Value: "NO-001"}})
	setUserID(c, "42")
	h.GetChargeOrderStatus(c)

	require.Equal(t, http.StatusInternalServerError, w.Code)
	resp := decodeResp(t, w)
	assert.Equal(t, "UPSTREAM_ERROR", resp.ErrorCode)
}

// ---------- GetChargeOrderDetail ----------

// TestGetChargeOrderDetailSuccess 成功路径：返回支付明细。
func TestGetChargeOrderDetailSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	gw := &stubGateway{detail: &elecDomain.PayHistoryDetailData{TranNo: "T-1", PayWayName: "微信", TranAmt: 100}}
	h := newTestHandler(gw, &stubDormRepo{})

	c, w := newGin(t, http.MethodGet, "/electricity/charge/orders/NO-001/detail", "", gin.Params{{Key: "orderNo", Value: "NO-001"}})
	setUserID(c, "42")
	h.GetChargeOrderDetail(c)

	require.Equal(t, http.StatusOK, w.Code)
	resp := decodeResp(t, w)
	assert.Equal(t, 200, resp.Code)
	require.NotNil(t, resp.Data)
}

// TestGetChargeOrderDetailUpstreamError 上游查询失败返回 500 + UPSTREAM_ERROR。
func TestGetChargeOrderDetailUpstreamError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubGateway{detailErr: errors.New("upstream down")}, &stubDormRepo{})

	c, w := newGin(t, http.MethodGet, "/electricity/charge/orders/NO-001/detail", "", gin.Params{{Key: "orderNo", Value: "NO-001"}})
	setUserID(c, "42")
	h.GetChargeOrderDetail(c)

	require.Equal(t, http.StatusInternalServerError, w.Code)
	resp := decodeResp(t, w)
	assert.Equal(t, "UPSTREAM_ERROR", resp.ErrorCode)
}

// ---------- 路由注册 ----------

// TestRegisterRoutes 路由可达：注册后各路由存在于路由表。
func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubGateway{}, &stubDormRepo{})
	r := gin.New()
	RegisterRoutes(h)(r)

	routes := make(map[string]bool)
	for _, rt := range r.Routes() {
		routes[rt.Method+" "+rt.Path] = true
	}
	assert.True(t, routes["GET /electricity/balance"], "缺少 GET /electricity/balance 路由")
	assert.True(t, routes["POST /electricity/charge/orders"], "缺少 POST /electricity/charge/orders 路由")
	assert.True(t, routes["GET /electricity/charge/orders/:orderNo"], "缺少 GET /electricity/charge/orders/:orderNo 路由")
	assert.True(t, routes["GET /electricity/charge/orders/:orderNo/detail"], "缺少 GET /electricity/charge/orders/:orderNo/detail 路由")
}
