package router

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"testing/fstest"

	"github.com/domye/campus/config"
	"github.com/domye/campus/pkg/httputil"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// TestMain 注入测试配置：NoRoute 兜底限流器需要 rate_limit 段（由 applyDefaults 补齐）。
func TestMain(m *testing.M) {
	config.SetForTesting(config.Config{})
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

func newTestFrontendFS(t *testing.T, index string) *httputil.CompressedEmbedFS {
	t.Helper()
	fs, err := httputil.NewCompressedEmbedFS(fstest.MapFS{
		"dist/index.html": &fstest.MapFile{Data: []byte(index)},
	}, "dist")
	require.NoError(t, err)
	return fs
}

// newTestEngine 组装带 NoRoute 兜底的引擎。
func newTestEngine(t *testing.T, index string) *gin.Engine {
	t.Helper()
	return newTestEngineWith(t, index, nil)
}

// newTestEngineWith 额外注入业务路由注册者，用于覆盖「已注册前缀」的判定。
func newTestEngineWith(t *testing.T, index string, registrants []Registrant) *gin.Engine {
	t.Helper()
	engine := gin.New()
	SetRouter(engine, registrants, newTestFrontendFS(t, index), newTestFrontendFS(t, "<html>status</html>"))
	return engine
}

func doGet(engine *gin.Engine, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

// TestNoRouteUnderModulePrefixStaysAPI 已注册模块前缀下的未注册子路径返回 404 信封，
// 裸前缀与未注册首段仍回落 SPA（前端入口/静态资源）。
// 回归：此前 isAPIPath 维护着一份手工清单，模块前缀大多不在其中，
// /dorm/{typo} 会返回 200 + SPA HTML。
func TestNoRouteUnderModulePrefixStaysAPI(t *testing.T) {
	engine := newTestEngineWith(t, "<html>admin</html>", []Registrant{
		func(r gin.IRouter) {
			r.GET("/dorm/buildings", func(c *gin.Context) { c.String(http.StatusOK, "ok") })
		},
	})

	for _, path := range []string{"/dorm/buldings", "/dorm/buildings/extra"} {
		rec := doGet(engine, path)
		require.Equal(t, http.StatusNotFound, rec.Code, "%s 应为 404", path)
		require.JSONEq(t, `{"code":404,"errorCode":"NOT_FOUND","message":"接口不存在"}`, rec.Body.String())
	}

	require.Equal(t, http.StatusOK, doGet(engine, "/dorm/buildings").Code, "已注册路由不受影响")
	// 裸前缀无路由注册，是前端入口形态（如 /admin），不得被当成 API。
	for _, path := range []string{"/portal/page", "/", "/dorm", "/admin"} {
		require.Equal(t, http.StatusOK, doGet(engine, path).Code, "%s 应回落 SPA", path)
	}
}

// TestAPIPathMatcher 前缀归属判定：子路径+已注册首段才算 API。
func TestAPIPathMatcher(t *testing.T) {
	matcher := newAPIPathMatcher(gin.RoutesInfo{
		{Method: http.MethodGet, Path: "/dorm/buildings"},
		{Method: http.MethodGet, Path: "/admin/calendar"},
		{Method: http.MethodGet, Path: "/status"},
	})

	for path, want := range map[string]bool{
		"/dorm/buldings":        true,
		"/dorm/buildings/extra": true,
		"/admin/calendar/x":     true,
		"/admin":                false, // 裸前缀 → SPA 入口
		"/admin/":               false,
		"/dorm":                 false,
		"/status":               false, // 裸路径不会进 NoRoute，判定为 false 不影响实际路由
		"/api/anything":         true,  // 非模块化 API 前缀
		"/portal/page":          false,
		"":                      false,
		"/":                     false,
	} {
		require.Equal(t, want, matcher.matches(path), "path=%q", path)
	}
}

// TestNoRouteAPIStaysUniformEnvelope 未匹配的 API 路径仍走统一错误信封。
func TestNoRouteAPIStaysUniformEnvelope(t *testing.T) {
	engine := newTestEngine(t, "<html>admin</html>")

	rec := doGet(engine, "/api/definitely-not-a-route")

	require.Equal(t, http.StatusNotFound, rec.Code)
	require.JSONEq(t, `{"code":404,"errorCode":"NOT_FOUND","message":"接口不存在"}`, rec.Body.String())
}

// TestNoRouteNonAPIServesSPA 非 API 路径仍回落到管理后台首页。
func TestNoRouteNonAPIServesSPA(t *testing.T) {
	engine := newTestEngine(t, "<html>admin</html>")

	rec := doGet(engine, "/portal/some-page")

	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), "admin")
}

// TestNoRouteAPIIsRateLimited 未匹配 API 路径的探测受限流约束。
// 回归：NoRoute 不在任何路由组内，此前没有限流，未认证的随机 path 可无限制造错误聚合条目。
func TestNoRouteAPIIsRateLimited(t *testing.T) {
	engine := newTestEngine(t, "<html>admin</html>")

	rejected := 0
	for i := 0; i < 60; i++ {
		if doGet(engine, "/api/probe").Code == http.StatusTooManyRequests {
			rejected++
		}
	}

	require.Positive(t, rejected, "超出 public 限流配额后应返回 429")
}

// TestNoRouteNonAPIIsNotRateLimited SPA 回落不受该限流影响（前端页面与静态资源仍需可达）。
func TestNoRouteNonAPIIsNotRateLimited(t *testing.T) {
	engine := newTestEngine(t, "<html>admin</html>")

	for i := 0; i < 60; i++ {
		require.Equal(t, http.StatusOK, doGet(engine, "/portal/page").Code)
	}
}

// TestImmutableAssetPathDetection 归属判断：只有带哈希的构建产物目录才走长缓存。
func TestImmutableAssetPathDetection(t *testing.T) {
	for _, path := range []string{"/assets/index-abc.js", "/status/assets/app.css"} {
		require.True(t, isImmutableAssetPath(path), "%s 应视为可长缓存产物", path)
	}
	for _, path := range []string{"/index.html", "/portal/page", "/api/dishes", "/status"} {
		require.False(t, isImmutableAssetPath(path), "%s 不应长缓存", path)
	}
}

// TestAssetResponsesAreCacheable 构建产物响应带 immutable 长缓存头。
// 回归：此前 /assets/* 无任何 Cache-Control，浏览器每次都重新下载。
func TestAssetResponsesAreCacheable(t *testing.T) {
	fs, err := httputil.NewCompressedEmbedFS(fstest.MapFS{
		"dist/index.html":           &fstest.MapFile{Data: []byte("<html>admin</html>")},
		"dist/assets/app-abc123.js": &fstest.MapFile{Data: []byte("console.log(1)")},
	}, "dist")
	require.NoError(t, err)

	engine := gin.New()
	SetRouter(engine, nil, fs, newTestFrontendFS(t, "<html>status</html>"))

	rec := doGet(engine, "/assets/app-abc123.js")
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "public, max-age=31536000, immutable", rec.Header().Get("Cache-Control"))

	spa := doGet(engine, "/portal/page")
	require.Equal(t, "no-cache", spa.Header().Get("Cache-Control"), "SPA 首页回落不得被长缓存")
}
