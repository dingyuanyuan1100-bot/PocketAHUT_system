package interfaces

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/news/application"
	newsdomain "github.com/domye/campus/internal/news/domain"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/jwt"
	"github.com/domye/campus/pkg/response"
	newsCache "github.com/domye/campus/storage/redis/news"
	"github.com/gin-gonic/gin"
	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/require"
)

const testJWTSecret = "test-jwt-secret"

// TestMain 初始化 gin 与 config：路由注册时的 Auth/APIRateLimit 中间件依赖 config。
func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	config.SetForTesting(config.Config{
		Auth: config.AuthConfig{JWTSecret: testJWTSecret},
	})
	os.Exit(m.Run())
}

// ---------- 依赖替身 ----------

// stubNewsCache 新闻缓存仓库替身：可配置命中结果，未命中返回错误走上游。
type stubNewsCache struct {
	articleHit bool
	article    newsdomain.ArticleContent
}

func (s *stubNewsCache) GetList(context.Context, string, any) error {
	return errors.New("cache miss")
}

func (s *stubNewsCache) SetList(context.Context, string, any, time.Duration) error {
	return nil
}

func (s *stubNewsCache) GetArticle(_ context.Context, _ string, _ bool, dest any) error {
	if !s.articleHit {
		return errors.New("cache miss")
	}
	*dest.(*newsdomain.ArticleContent) = s.article
	return nil
}

func (s *stubNewsCache) SetArticle(context.Context, string, bool, any, time.Duration) error {
	return nil
}

var _ newsCache.NewsCacheRepoInterface = (*stubNewsCache)(nil)

// ---------- 上游模拟 ----------

// newTLSRoutingClient 构造所有出站连接重定向到 srv 的 resty 客户端（TLS 校验关闭）。
func newTLSRoutingClient(t *testing.T, srv *httptest.Server) *resty.Client {
	t.Helper()
	addr := srv.Listener.Addr().String()
	tr := &http.Transport{
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, network, addr)
		},
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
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
	academicListHTML = `<div class="scienceYield"><ul><li><a href="../info/1001/10001.htm"><h3>学业通知标题</h3><span class="time">2026年1月5日</span><p>通知内容摘要</p></a></li></ul></div>`
	articleHTML      = `<html><head><title>文章标题</title></head><body><div id="vsb_content"><p>正文段落</p></div></body></html>`
)

// ---------- gin 上下文辅助 ----------

// newHandler 构造注入给定 client 的 Handler（缓存仓库用默认 miss 替身）。
func newHandler(client *resty.Client) *Handler {
	return NewHandler(application.NewService(&stubNewsCache{}, client, nil))
}

// newGinContext 构造直接调用 handler 的 gin 上下文；userID 为空时不注入（模拟未认证）。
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

// dataAs 将响应 data 反序列化为指定类型。
func dataAs[T any](t *testing.T, resp response.Response) T {
	t.Helper()
	raw, err := json.Marshal(resp.Data)
	require.NoError(t, err)
	var v T
	require.NoError(t, json.Unmarshal(raw, &v))
	return v
}

// ---------- GetArticle ----------

func TestGetArticle_MissingParam(t *testing.T) {
	c, rec := newGinContext(t, "/news/article", "u1")

	NewHandler(application.NewService(&stubNewsCache{}, nil, nil)).GetArticle(c)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	resp := decodeResponse(t, rec)
	require.Equal(t, "MISSING_PARAM", resp.ErrorCode)
}

func TestGetArticle_Success(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(articleHTML))
	}))
	t.Cleanup(srv.Close)
	c, rec := newGinContext(t, "/news/article?url=https://news.ahut.edu.cn/info/1001/10001.htm", "u1")

	newHandler(newTLSRoutingClient(t, srv)).GetArticle(c)

	require.Equal(t, http.StatusOK, rec.Code)
	resp := decodeResponse(t, rec)
	require.Equal(t, 200, resp.Code)
	content := dataAs[newsdomain.ArticleContent](t, resp)
	require.Equal(t, "文章标题", content.Title)
	require.Contains(t, content.Content, "正文段落")
}

func TestGetArticle_UpstreamError(t *testing.T) {
	c, rec := newGinContext(t, "/news/article?url=https://news.ahut.edu.cn/info/1001/10001.htm", "u1")

	newHandler(resty.New().SetTransport(errRoundTripper{})).GetArticle(c)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	resp := decodeResponse(t, rec)
	require.Equal(t, "UPSTREAM_ERROR", resp.ErrorCode)
}

// ---------- GetNews ----------

func TestGetNews_SuccessWithType(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(academicListHTML))
	}))
	t.Cleanup(srv.Close)
	c, rec := newGinContext(t, "/news?type=academic", "")

	newHandler(newTLSRoutingClient(t, srv)).GetNews(c)

	require.Equal(t, http.StatusOK, rec.Code)
	resp := decodeResponse(t, rec)
	items := dataAs[[]newsdomain.NewsItem](t, resp)
	require.Len(t, items, 1)
	require.Equal(t, "学业通知标题", items[0].Title)
}

func TestGetNews_UpstreamError(t *testing.T) {
	c, rec := newGinContext(t, "/news?type=academic", "")

	newHandler(resty.New().SetTransport(errRoundTripper{})).GetNews(c)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	resp := decodeResponse(t, rec)
	require.Equal(t, "UPSTREAM_ERROR", resp.ErrorCode)
}

// ---------- 路由注册与可达性 ----------

func TestRegisterRoutes_NewsRoutesRegistered(t *testing.T) {
	r := gin.New()
	RegisterRoutes(NewHandler(application.NewService(&stubNewsCache{}, nil, nil)))(r)

	var got []string
	for _, rt := range r.Routes() {
		got = append(got, rt.Method+" "+rt.Path)
	}
	require.Contains(t, got, "GET /news")
	require.Contains(t, got, "GET /news/article")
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

// TestNewsRoutes_EndToEnd 走完整路由链验证可达：/news 公开、/news/article 需认证。
func TestNewsRoutes_EndToEnd(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(academicListHTML))
	}))
	t.Cleanup(srv.Close)
	engine := gin.New()
	RegisterRoutes(newHandler(newTLSRoutingClient(t, srv)))(engine)

	// 公开列表路由无需 token。
	rec := doRequest(t, engine, http.MethodGet, "/news?type=academic", "")
	require.Equal(t, http.StatusOK, rec.Code)
	resp := decodeResponse(t, rec)
	require.Equal(t, 200, resp.Code)

	// 文章路由未认证 → 401；认证后 → 200。
	rec = doRequest(t, engine, http.MethodGet, "/news/article?url=x", "")
	require.Equal(t, http.StatusUnauthorized, rec.Code)
	rec = doRequest(t, engine, http.MethodGet, "/news/article?url=https://news.ahut.edu.cn/info/1001/10001.htm", authToken(t))
	require.Equal(t, http.StatusOK, rec.Code)
}
