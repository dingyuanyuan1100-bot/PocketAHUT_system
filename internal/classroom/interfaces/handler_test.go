package interfaces

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/classroom/application"
	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/jwt"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

const testJWTSecret = "test-jwt-secret"

// TestMain 初始化 gin 与 config：Auth/APIRateLimit 中间件依赖 config。
func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	config.SetForTesting(config.Config{
		Auth: config.AuthConfig{JWTSecret: testJWTSecret},
	})
	os.Exit(m.Run())
}

// ---------- 上游模拟 ----------

// newRoutingClient 构造所有出站连接重定向到 srv 的 ClassroomClient（http 基础地址）。
func newRoutingClient(t *testing.T, srv *httptest.Server) client.ClassroomClient {
	t.Helper()
	addr := srv.Listener.Addr().String()
	tr := &http.Transport{
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, network, addr)
		},
	}
	t.Cleanup(tr.CloseIdleConnections)
	return client.NewClassroomClient(tr, "")
}

// errTransport 恒失败的上游传输，覆盖请求出错分支。
type errTransport struct{}

func (errTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("dial tcp: connection refused")
}

// ---------- gin 上下文辅助 ----------

// newGinContext 构造直接调用 handler 的 gin 上下文（注入 userID）。
func newGinContext(t *testing.T, target, userID string) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, target, nil)
	if userID != "" {
		c.Set(middleware.ContextKeyUserID, userID)
	}
	return c, rec
}

// decodeResponse 解析统一响应结构。
func decodeResponse(t *testing.T, rec *httptest.ResponseRecorder) response.Response {
	t.Helper()
	var resp response.Response
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	return resp
}

// ---------- GetFreeClassrooms ----------

// freeQuery 构造合法的空教室查询参数串。
const freeQuery = "XQMC=%E4%B8%9C%E6%A0%A1%E5%8C%BA&LHMC=%E4%B8%80%E6%95%99&queryDate=2026-06-20&timeSlot=1-2"

func TestGetFreeClassrooms_BindError(t *testing.T) {
	// 缺少必填参数 → BindQuery 失败 → 400。
	c, rec := newGinContext(t, "/classroom/free", "u1")
	NewHandler(application.NewService(client.NewClassroomClient(nil, ""))).GetFreeClassrooms(c)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Equal(t, "INVALID_PARAM", decodeResponse(t, rec).ErrorCode)
}

func TestGetFreeClassrooms_InvalidTimeSlot(t *testing.T) {
	c, rec := newGinContext(t, "/classroom/free?XQMC=x&LHMC=y&queryDate=2026-06-20&timeSlot=10-12", "u1")
	NewHandler(application.NewService(client.NewClassroomClient(nil, ""))).GetFreeClassrooms(c)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Equal(t, "INVALID_PARAM", decodeResponse(t, rec).ErrorCode)
}

func TestGetFreeClassrooms_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/prod-api/system/info/free", r.URL.Path)
		require.Equal(t, "1-2", r.URL.Query().Get("timeSlot"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"total":1,"rows":[{"ZWS":"A101","JSMC":"一教101","timeSlots":{"01":0,"02":0}}]}`))
	}))
	t.Cleanup(srv.Close)
	c, rec := newGinContext(t, "/classroom/free?"+freeQuery, "u1")

	NewHandler(application.NewService(newRoutingClient(t, srv))).GetFreeClassrooms(c)

	require.Equal(t, http.StatusOK, rec.Code)
	resp := decodeResponse(t, rec)
	require.Equal(t, 200, resp.Code)
}

func TestGetFreeClassrooms_UpstreamError(t *testing.T) {
	c, rec := newGinContext(t, "/classroom/free?"+freeQuery, "u1")
	NewHandler(application.NewService(client.NewClassroomClient(&http.Transport{
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return nil, errors.New("dial tcp: connection refused")
		},
	}, ""))).GetFreeClassrooms(c)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	require.Equal(t, "UPSTREAM_ERROR", decodeResponse(t, rec).ErrorCode)
}

// ---------- 路由注册与可达性 ----------

func TestRegisterRoutes_ClassroomRoutesRegistered(t *testing.T) {
	r := gin.New()
	RegisterRoutes(NewHandler(nil))(r)

	var got []string
	for _, rt := range r.Routes() {
		got = append(got, rt.Method+" "+rt.Path)
	}
	require.Contains(t, got, "GET /classroom/free")
}

// authToken 生成测试 JWT（与 TestMain 注入的密钥一致）。
func authToken(t *testing.T) string {
	t.Helper()
	token, err := jwt.GenerateToken("u1", "u1", testJWTSecret)
	require.NoError(t, err)
	return token
}

// doRequest 向 engine 发请求并返回响应记录器。
func doRequest(t *testing.T, engine *gin.Engine, method, target, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

// TestClassroomRoutes_EndToEnd 走完整路由链验证可达性与认证中间件。
func TestClassroomRoutes_EndToEnd(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"total":0,"rows":[]}`))
	}))
	t.Cleanup(srv.Close)
	engine := gin.New()
	RegisterRoutes(NewHandler(application.NewService(newRoutingClient(t, srv))))(engine)

	rec := doRequest(t, engine, http.MethodGet, "/classroom/free?"+freeQuery, "")
	require.Equal(t, http.StatusUnauthorized, rec.Code)
	rec = doRequest(t, engine, http.MethodGet, "/classroom/free?"+freeQuery, authToken(t))
	require.Equal(t, http.StatusOK, rec.Code)
}
