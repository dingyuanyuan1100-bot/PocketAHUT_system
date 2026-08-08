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
	"time"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/library/application"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/require"
)

const testJWTSecret = "test-jwt-secret"

// TestMain 初始化 gin 与 config：路由注册时的 APIRateLimit 中间件依赖 config。
func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	config.SetForTesting(config.Config{
		Auth: config.AuthConfig{JWTSecret: testJWTSecret},
	})
	os.Exit(m.Run())
}

// ---------- 上游模拟 ----------

// newRoutingClient 构造所有出站连接重定向到 srv 的 resty 客户端（http 基础地址）。
func newRoutingClient(t *testing.T, srv *httptest.Server) *resty.Client {
	t.Helper()
	addr := srv.Listener.Addr().String()
	tr := &http.Transport{
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, network, addr)
		},
	}
	t.Cleanup(tr.CloseIdleConnections)
	return resty.New().SetTransport(tr).SetTimeout(5 * time.Second)
}

// errRoundTripper 恒失败的上游传输，覆盖 resty 请求出错分支。
type errRoundTripper struct{}

func (errRoundTripper) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("dial tcp: connection refused")
}

const (
	searchHTML = `<div class="weui_panel_hd">共2条结果</div>
<a class="weui_media_box weui_media_appmsg" href="/m/weixin/wdetail.action?id=1001">
  <div class="weui_media_title">Go语言程序设计</div>
  <div class="weui_media_desc">I247.5 余华 / 作家出版社 / 1998</div>
</a>`

	detailHTML = `<div class="weui_media_title">Go语言程序设计</div>
<div class="weui_media_desc"><a>张三</a><a>李四</a></div>
<div class="weui_media_info_meta">ISBN：978-7-111-12345-6</div>
<div class="weui_panel">
  <div class="weui_panel_hd">馆藏信息</div>
  <div class="weui_media_box weui_media_appmsg">
    <div class="weui_media_title">TP312-1</div>
    <div class="weui_media_info_meta">馆藏(2) / 可借(2)</div>
  </div>
</div>`
)

// ---------- gin 上下文辅助 ----------

// newGinContext 构造直接调用 handler 的 gin 上下文（图书馆路由无需认证）。
func newGinContext(t *testing.T, target string) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, target, nil)
	return c, rec
}

// decodeResponse 解析统一响应结构。
func decodeResponse(t *testing.T, rec *httptest.ResponseRecorder) response.Response {
	t.Helper()
	var resp response.Response
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	return resp
}

// ---------- SearchBooks ----------

func TestSearchBooks_MissingKeyword(t *testing.T) {
	c, rec := newGinContext(t, "/library/search")
	NewHandler(application.NewService(nil)).SearchBooks(c)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Equal(t, "MISSING_PARAM", decodeResponse(t, rec).ErrorCode)
}

func TestSearchBooks_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/m/weixin/wsearch.action", r.URL.Path)
		require.Equal(t, "go", r.URL.Query().Get("q"))
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(searchHTML))
	}))
	t.Cleanup(srv.Close)
	c, rec := newGinContext(t, "/library/search?keyword=go")

	NewHandler(application.NewService(newRoutingClient(t, srv))).SearchBooks(c)

	require.Equal(t, http.StatusOK, rec.Code)
	resp := decodeResponse(t, rec)
	require.Equal(t, 200, resp.Code)
}

func TestSearchBooks_UpstreamError(t *testing.T) {
	c, rec := newGinContext(t, "/library/search?keyword=go")
	NewHandler(application.NewService(resty.New().SetTransport(errRoundTripper{}))).SearchBooks(c)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	require.Equal(t, "UPSTREAM_ERROR", decodeResponse(t, rec).ErrorCode)
}

// ---------- GetBookDetail ----------

func TestGetBookDetail_MissingID(t *testing.T) {
	c, rec := newGinContext(t, "/library/detail")
	NewHandler(application.NewService(nil)).GetBookDetail(c)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Equal(t, "MISSING_PARAM", decodeResponse(t, rec).ErrorCode)
}

func TestGetBookDetail_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/m/weixin/wdetail.action", r.URL.Path)
		require.Equal(t, "1001", r.URL.Query().Get("id"))
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(detailHTML))
	}))
	t.Cleanup(srv.Close)
	c, rec := newGinContext(t, "/library/detail?id=1001")

	NewHandler(application.NewService(newRoutingClient(t, srv))).GetBookDetail(c)

	require.Equal(t, http.StatusOK, rec.Code)
	resp := decodeResponse(t, rec)
	require.Equal(t, 200, resp.Code)
}

func TestGetBookDetail_UpstreamError(t *testing.T) {
	c, rec := newGinContext(t, "/library/detail?id=1001")
	NewHandler(application.NewService(resty.New().SetTransport(errRoundTripper{}))).GetBookDetail(c)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	require.Equal(t, "UPSTREAM_ERROR", decodeResponse(t, rec).ErrorCode)
}

// ---------- 路由注册与可达性 ----------

func TestRegisterRoutes_LibraryRoutesRegistered(t *testing.T) {
	r := gin.New()
	RegisterRoutes(NewHandler(nil))(r)

	var got []string
	for _, rt := range r.Routes() {
		got = append(got, rt.Method+" "+rt.Path)
	}
	require.Contains(t, got, "GET /library/search")
	require.Contains(t, got, "GET /library/detail")
}

// doRequest 向 engine 发请求并返回响应记录器。
func doRequest(t *testing.T, engine *gin.Engine, method, target string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

// TestLibraryRoutes_EndToEnd 走完整路由链验证公开路由可达。
func TestLibraryRoutes_EndToEnd(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(searchHTML))
	}))
	t.Cleanup(srv.Close)
	engine := gin.New()
	RegisterRoutes(NewHandler(application.NewService(newRoutingClient(t, srv))))(engine)

	rec := doRequest(t, engine, http.MethodGet, "/library/search?keyword=go")
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, 200, decodeResponse(t, rec).Code)
}
