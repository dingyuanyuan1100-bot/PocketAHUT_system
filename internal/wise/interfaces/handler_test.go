package interfaces

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/internal/wise/application"
	wiseDomain "github.com/domye/campus/internal/wise/domain"
	"github.com/domye/campus/pkg/jwt"
	"github.com/domye/campus/pkg/response"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
	wiseCache "github.com/domye/campus/storage/redis/wise"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testWiseJWTSecret = "test-wise-jwt-secret"

// TestMain 初始化 gin 与 config：Auth/APIRateLimit 中间件与子系统密码解密依赖 config。
func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	config.SetForTesting(config.Config{
		Auth:     config.AuthConfig{JWTSecret: testWiseJWTSecret},
		Database: config.DatabaseConfig{SysPasswordEncryptKey: "test-wise-handler-key"},
	})
	os.Exit(m.Run())
}

// ---------- 依赖替身 ----------
// 大接口用嵌入占位（未覆盖的方法在测试中不会被调用），只显式实现被测方法。

type stubGateway struct {
	application.WiseGateway
	loginFunc          func(ctx context.Context, portalURL, token string) (*wiseDomain.Session, error)
	scanPosFunc        func(ctx context.Context, portalURL string, cookies map[string]string) (*wiseDomain.ScanPosResponse, error)
	queryOrderListFunc func(ctx context.Context, cookies map[string]string) ([]wiseDomain.OrderListResponse, error)
	selectPurseFunc    func(ctx context.Context, siteID, purseNum int, cookies map[string]string) (*wiseDomain.PurseInfo, error)
	getQuoteFunc       func(ctx context.Context, siteID, posMode, num int, cookies map[string]string) (*wiseDomain.QuoteResponse, error)
	startOrderFunc     func(ctx context.Context, req *wiseDomain.StartOrderRequest, cookies map[string]string) (*wiseDomain.StartOrderResponse, error)
	ctrlPortFunc       func(ctx context.Context, req *wiseDomain.CmdCtrlOrderPortRequest, cookies map[string]string) error
}

func (g *stubGateway) SelectPurse(ctx context.Context, siteID, purseNum int, cookies map[string]string) (*wiseDomain.PurseInfo, error) {
	return g.selectPurseFunc(ctx, siteID, purseNum, cookies)
}

func (g *stubGateway) GetQuote(ctx context.Context, siteID, posMode, num int, cookies map[string]string) (*wiseDomain.QuoteResponse, error) {
	return g.getQuoteFunc(ctx, siteID, posMode, num, cookies)
}

func (g *stubGateway) StartOrder(ctx context.Context, req *wiseDomain.StartOrderRequest, cookies map[string]string) (*wiseDomain.StartOrderResponse, error) {
	return g.startOrderFunc(ctx, req, cookies)
}

func (g *stubGateway) CmdCtrlOrderPort(ctx context.Context, req *wiseDomain.CmdCtrlOrderPortRequest, cookies map[string]string) error {
	return g.ctrlPortFunc(ctx, req, cookies)
}

func (g *stubGateway) Login(ctx context.Context, portalURL, token string) (*wiseDomain.Session, error) {
	return g.loginFunc(ctx, portalURL, token)
}

func (g *stubGateway) ScanPos(ctx context.Context, portalURL string, cookies map[string]string) (*wiseDomain.ScanPosResponse, error) {
	return g.scanPosFunc(ctx, portalURL, cookies)
}

func (g *stubGateway) QueryOrderList(ctx context.Context, cookies map[string]string) ([]wiseDomain.OrderListResponse, error) {
	return g.queryOrderListFunc(ctx, cookies)
}

type stubCache struct {
	wiseCache.SessionCacheRepoInterface
	mu      sync.Mutex
	session *wiseDomain.Session
	portal  string
}

func (c *stubCache) GetSession(context.Context, string) (*wiseDomain.Session, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.session, nil
}

func (c *stubCache) SetSession(_ context.Context, _ string, session *wiseDomain.Session, _ time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.session = session
	return nil
}

func (c *stubCache) DelSession(context.Context, string) error { return nil }

func (c *stubCache) GetPortal(context.Context, string) (string, error) { return c.portal, nil }

func (c *stubCache) SetPortal(_ context.Context, _ string, portalURL string, _ time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.portal = portalURL
	return nil
}

type stubCredRepo struct {
	extSysUserCache.SysCredentialRepoInterface
	mu       sync.Mutex
	stored   string
	storedOK bool
}

func (s *stubCredRepo) Get(context.Context, string, string) (*extSysUserCache.SysCredential, error) {
	return nil, nil
}

func (s *stubCredRepo) Set(_ context.Context, _, _, token string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stored, s.storedOK = token, true
	return nil
}

type stubUserRepo struct {
	extSysUserDB.ExtUserRepoInterface
}

func (s *stubUserRepo) GetSysUserByUserID(context.Context, string, string) (*extSysUserDB.SysUser, error) {
	return &extSysUserDB.SysUser{UserID: "u1", Username: "acc1"}, nil
}

// newTestRouter 构造完整路由链（含 APIRateLimit + Auth 中间件），返回 engine 与替身。
func newTestRouter(gw *stubGateway, cache *stubCache, cred *stubCredRepo) *gin.Engine {
	svc := application.NewService(gw, cache, cred, nil, credential.NewResolver(&stubUserRepo{}))
	engine := gin.New()
	engine.Use(middleware.SystemCredsMiddleware())
	RegisterRoutes(NewHandler(svc))(engine)
	return engine
}

// cachedSessionCache 预置一条有效会话，避免测试触发登录链路。
func cachedSessionCache() *stubCache {
	return &stubCache{session: &wiseDomain.Session{
		PortalURL: "https://88wise.com/am/x?b=1&i=2",
		SiteID:    267,
		PurseNum:  2843,
		Cookies:   map[string]string{"User": "u"},
	}}
}

func authToken(t *testing.T) string {
	t.Helper()
	token, err := jwt.GenerateToken("u1", "u1", testWiseJWTSecret)
	require.NoError(t, err)
	return token
}

var wiseTestCreds = credential.SystemCredsMap{"vpncas": {Account: "vpn_u", Password: "vpn_p"}}

func doRequest(t *testing.T, engine *gin.Engine, method, target, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *strings.Reader
	if body == "" {
		reader = strings.NewReader("")
	} else {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, target, reader)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	// 注入子系统凭证到请求头
	credsJSON, _ := json.Marshal(wiseTestCreds)
	req.Header.Set("X-System-Creds", base64.StdEncoding.EncodeToString(credsJSON))
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder) response.Response {
	t.Helper()
	var resp response.Response
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	return resp
}

// ---------- 路由与鉴权 ----------

func TestWiseRoutesRequireAuth(t *testing.T) {
	engine := newTestRouter(&stubGateway{}, cachedSessionCache(), &stubCredRepo{})
	cases := []struct{ method, target, body string }{
		{http.MethodPost, "/wise/scan", `{"url":"https://88wise.com/am/x"}`},
		{http.MethodPost, "/wise/pay", `{"posID":1}`},
		{http.MethodPost, "/wise/ctrl", `{"serial":"S1","orderAct":2}`},
		{http.MethodGet, "/wise/orders", ""},
	}
	for _, tc := range cases {
		rec := doRequest(t, engine, tc.method, tc.target, "", tc.body)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, "%s %s 未带 JWT 应 401", tc.method, tc.target)
	}
}

// ---------- ScanDevice ----------

func TestScanDeviceHandlerMissingURL(t *testing.T) {
	engine := newTestRouter(&stubGateway{}, cachedSessionCache(), &stubCredRepo{})

	rec := doRequest(t, engine, http.MethodPost, "/wise/scan", authToken(t), `{}`)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, "INVALID_PARAM", decodeBody(t, rec).ErrorCode)
}

func TestScanDeviceHandlerSuccess(t *testing.T) {
	gw := &stubGateway{scanPosFunc: func(_ context.Context, portalURL string, cookies map[string]string) (*wiseDomain.ScanPosResponse, error) {
		require.Equal(t, "https://88wise.com/am/x?b=1&i=2", portalURL)
		require.Equal(t, "u", cookies["User"])
		return &wiseDomain.ScanPosResponse{
			Site: wiseDomain.ScanSite{ID: 267, Name: "安徽工业大学"},
			Pos:  wiseDomain.ScanPos{ID: 163315, Name: "J1-401", Mode: wiseDomain.PosMode{ID: 1001, Name: "单路控水"}},
		}, nil
	}}
	engine := newTestRouter(gw, cachedSessionCache(), &stubCredRepo{})

	rec := doRequest(t, engine, http.MethodPost, "/wise/scan", authToken(t), `{"url":"https://88wise.com/am/x?b=1&i=2"}`)

	require.Equal(t, http.StatusOK, rec.Code)
	resp := decodeBody(t, rec)
	require.Equal(t, 200, resp.Code)
	raw, err := json.Marshal(resp.Data)
	require.NoError(t, err)
	var info application.DeviceInfo
	require.NoError(t, json.Unmarshal(raw, &info))
	assert.Equal(t, "J1-401", info.PosName)
	assert.Equal(t, "安徽工业大学", info.SiteName)
}

// ---------- TodayOrders ----------

func TestTodayOrdersHandlerSuccess(t *testing.T) {
	gw := &stubGateway{queryOrderListFunc: func(context.Context, map[string]string) ([]wiseDomain.OrderListResponse, error) {
		return []wiseDomain.OrderListResponse{{Serial: "S001", Prepay: 1.5, ActualPay: 1.5}}, nil
	}}
	engine := newTestRouter(gw, cachedSessionCache(), &stubCredRepo{})

	rec := doRequest(t, engine, http.MethodGet, "/wise/orders", authToken(t), "")

	require.Equal(t, http.StatusOK, rec.Code)
	resp := decodeBody(t, rec)
	require.Equal(t, 200, resp.Code)
	raw, err := json.Marshal(resp.Data)
	require.NoError(t, err)
	var orders []application.OrderVO
	require.NoError(t, json.Unmarshal(raw, &orders))
	require.Len(t, orders, 1)
	assert.Equal(t, "S001", orders[0].Serial)
}

// ---------- 请求体绑定 ----------

func TestCtrlOrderPortHandlerMissingSerial(t *testing.T) {
	engine := newTestRouter(&stubGateway{}, cachedSessionCache(), &stubCredRepo{})

	rec := doRequest(t, engine, http.MethodPost, "/wise/ctrl", authToken(t), `{"orderAct":2}`)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, "INVALID_PARAM", decodeBody(t, rec).ErrorCode)
}

func TestPayHandlerMissingPosID(t *testing.T) {
	engine := newTestRouter(&stubGateway{}, cachedSessionCache(), &stubCredRepo{})

	rec := doRequest(t, engine, http.MethodPost, "/wise/pay", authToken(t), `{}`)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, "INVALID_PARAM", decodeBody(t, rec).ErrorCode)
}

// ---------- 请求头 idToken 透传 ----------

// TestHeaderTokenStoredOnColdStart 冷启动（无缓存会话）时X-Id-Token 必须被透传并落缓存，
// 以便后续无请求头的调用复用，避免每次业务请求都触发 CAS 登录（上游风控）。
func TestHeaderTokenStoredOnColdStart(t *testing.T) {
	gw := &stubGateway{
		loginFunc: func(_ context.Context, portalURL, token string) (*wiseDomain.Session, error) {
			require.Equal(t, "id-token-from-client", token, "应使用请求头 idToken 建会话")
			return &wiseDomain.Session{PortalURL: portalURL, SiteID: 1, Cookies: map[string]string{"User": "u"}}, nil
		},
		queryOrderListFunc: func(context.Context, map[string]string) ([]wiseDomain.OrderListResponse, error) {
			return nil, nil
		},
	}
	cred := &stubCredRepo{}
	engine := newTestRouter(gw, &stubCache{portal: "https://88wise.com/am/x"}, cred)

	req := httptest.NewRequest(http.MethodGet, "/wise/orders", strings.NewReader(""))
	req.Header.Set("Authorization", "Bearer "+authToken(t))
	req.Header.Set("X-Id-Token", "id-token-from-client")
	// 注入子系统凭证
	credsJSON, _ := json.Marshal(wiseTestCreds)
	req.Header.Set("X-System-Creds", base64.StdEncoding.EncodeToString(credsJSON))
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	cred.mu.Lock()
	defer cred.mu.Unlock()
	assert.True(t, cred.storedOK, "X-Id-Token 应被写入凭证缓存")
	assert.Equal(t, "id-token-from-client", cred.stored)
}

// ---------- 成功路径与上游错误映射 ----------

// newPayGateway 支付链路全成功的替身。
func newPayGateway() *stubGateway {
	return &stubGateway{
		selectPurseFunc: func(context.Context, int, int, map[string]string) (*wiseDomain.PurseInfo, error) {
			return &wiseDomain.PurseInfo{}, nil
		},
		getQuoteFunc: func(context.Context, int, int, int, map[string]string) (*wiseDomain.QuoteResponse, error) {
			return &wiseDomain.QuoteResponse{Options: []wiseDomain.QuoteOption{{Index: 0, Qty: 1, Price: 1, Active: true}}}, nil
		},
		startOrderFunc: func(context.Context, *wiseDomain.StartOrderRequest, map[string]string) (*wiseDomain.StartOrderResponse, error) {
			return &wiseDomain.StartOrderResponse{Serial: "S001"}, nil
		},
	}
}

func TestPayHandlerSuccess(t *testing.T) {
	engine := newTestRouter(newPayGateway(), cachedSessionCache(), &stubCredRepo{})

	rec := doRequest(t, engine, http.MethodPost, "/wise/pay", authToken(t), `{"posID":123,"optionIndex":0}`)

	require.Equal(t, http.StatusOK, rec.Code)
	raw, err := json.Marshal(decodeBody(t, rec).Data)
	require.NoError(t, err)
	var result application.PayResult
	require.NoError(t, json.Unmarshal(raw, &result))
	assert.Equal(t, "S001", result.Serial)
}

func TestPayHandlerUpstreamBusinessError(t *testing.T) {
	gw := newPayGateway()
	gw.startOrderFunc = func(context.Context, *wiseDomain.StartOrderRequest, map[string]string) (*wiseDomain.StartOrderResponse, error) {
		return nil, &wiseDomain.WiseAPIError{Code: 2001, Msg: "余额不足"}
	}
	engine := newTestRouter(gw, cachedSessionCache(), &stubCredRepo{})

	rec := doRequest(t, engine, http.MethodPost, "/wise/pay", authToken(t), `{"posID":123,"optionIndex":0}`)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	resp := decodeBody(t, rec)
	assert.Equal(t, "UPSTREAM_ERROR", resp.ErrorCode)
	assert.Equal(t, "余额不足", resp.Message)
}

func TestCtrlOrderPortHandlerSuccess(t *testing.T) {
	gw := &stubGateway{ctrlPortFunc: func(context.Context, *wiseDomain.CmdCtrlOrderPortRequest, map[string]string) error {
		return nil
	}}
	engine := newTestRouter(gw, cachedSessionCache(), &stubCredRepo{})

	rec := doRequest(t, engine, http.MethodPost, "/wise/ctrl", authToken(t), `{"serial":"S1","orderAct":4}`)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, 200, decodeBody(t, rec).Code)
}

func TestScanDeviceHandlerUpstreamError(t *testing.T) {
	gw := &stubGateway{scanPosFunc: func(context.Context, string, map[string]string) (*wiseDomain.ScanPosResponse, error) {
		return nil, errors.New("upstream down")
	}}
	engine := newTestRouter(gw, cachedSessionCache(), &stubCredRepo{})

	rec := doRequest(t, engine, http.MethodPost, "/wise/scan", authToken(t), `{"url":"https://88wise.com/am/x"}`)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.Equal(t, "UPSTREAM_ERROR", decodeBody(t, rec).ErrorCode)
}

func TestTodayOrdersHandlerUpstreamError(t *testing.T) {
	gw := &stubGateway{queryOrderListFunc: func(context.Context, map[string]string) ([]wiseDomain.OrderListResponse, error) {
		return nil, errors.New("upstream down")
	}}
	engine := newTestRouter(gw, cachedSessionCache(), &stubCredRepo{})

	rec := doRequest(t, engine, http.MethodGet, "/wise/orders", authToken(t), "")

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.Equal(t, "UPSTREAM_ERROR", decodeBody(t, rec).ErrorCode)
}
