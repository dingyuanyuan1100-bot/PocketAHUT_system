package interfaces

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/perf_metrics/application"
	"github.com/domye/campus/pkg/response"
	perfdb "github.com/domye/campus/storage/database/perf_metrics"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// 降级声明（R3.1）：
// perf_metrics 的 Service 依赖具体 *perfdb.Repo / *perfredis.Repo。perfdb.Repo 需真实 DB，
// perfredis.Repo 需真实 Redis，均无法从 interfaces 包以替身替代（非接口注入）。
// 测试策略：用 gorm postgres 驱动 + 不可达 DSN 构造 Service（驱动连接惰性，查询返回错误而非 panic），
// 仅覆盖可独立测的【参数校验(400)】与【上游错误映射(500)】分支；成功(200)分支需真实 DB/Redis，不覆盖。

// newPerfSvc 构造一个 DB 查询必然失败的 Service（无真实 DB）。
func newPerfSvc(t *testing.T) *application.Service {
	t.Helper()
	// 惰性连接：禁用自动 ping，构造不触网；首次查询时才返回连接错误（→ 500）。
	db, err := gorm.Open(gormpostgres.New(gormpostgres.Config{
		DSN: "postgres://postgres:test@127.0.0.1:1/perftest?sslmode=disable",
	}), &gorm.Config{DisableAutomaticPing: true})
	require.NoError(t, err)
	return application.NewService(perfdb.NewRepo(db), nil, config.PerfMetricsConfig{BucketMinutes: 5})
}

// newPerfRouter 通过 Provide 注册全部路由（adminAuth 用透传替身）。
func newPerfRouter(t *testing.T, svc *application.Service) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	for _, reg := range Provide(svc, func(c *gin.Context) { c.Next() }) {
		reg(r)
	}
	return r
}

func perfRequest(r *gin.Engine, method, path string, body []byte) *httptest.ResponseRecorder {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func perfDecode(t *testing.T, w *httptest.ResponseRecorder) response.Response {
	t.Helper()
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	return resp
}

func TestPerfRegisterRoutes(t *testing.T) {
	r := newPerfRouter(t, newPerfSvc(t))
	require.Len(t, r.Routes(), 7)

	var paths []string
	for _, rt := range r.Routes() {
		paths = append(paths, rt.Method+" "+rt.Path)
	}
	for _, want := range []string{
		"GET /api/perf-metrics/summary",
		"GET /api/perf-metrics/detail",
		"GET /api/perf-metrics/hourly",
		"GET /admin/perf-metrics/paths",
		"POST /admin/perf-metrics/paths",
		"PUT /admin/perf-metrics/paths/:id",
		"DELETE /admin/perf-metrics/paths/:id",
	} {
		require.Contains(t, paths, want)
	}
}

func TestPerfGetSummary(t *testing.T) {
	// DB 不可达 → 上游错误映射为 500 INTERNAL_ERROR
	w := perfRequest(newPerfRouter(t, newPerfSvc(t)), http.MethodGet, "/api/perf-metrics/summary", nil)
	require.Equal(t, http.StatusInternalServerError, w.Code)
	resp := perfDecode(t, w)
	require.Equal(t, "INTERNAL_ERROR", resp.ErrorCode)
}

func TestPerfGetDetail(t *testing.T) {
	t.Run("缺少 name 返回 400 MISSING_PARAM", func(t *testing.T) {
		w := perfRequest(newPerfRouter(t, newPerfSvc(t)), http.MethodGet, "/api/perf-metrics/detail", nil)
		require.Equal(t, http.StatusBadRequest, w.Code)
		resp := perfDecode(t, w)
		require.Equal(t, "MISSING_PARAM", resp.ErrorCode)
	})

	t.Run("dimension 非法返回 400 INVALID_PARAM", func(t *testing.T) {
		w := perfRequest(newPerfRouter(t, newPerfSvc(t)), http.MethodGet, "/api/perf-metrics/detail?name=/api/foo&dimension=bad", nil)
		require.Equal(t, http.StatusBadRequest, w.Code)
		resp := perfDecode(t, w)
		require.Equal(t, "INVALID_PARAM", resp.ErrorCode)
	})

	t.Run("参数合法但 DB 不可达映射为 500", func(t *testing.T) {
		w := perfRequest(newPerfRouter(t, newPerfSvc(t)), http.MethodGet, "/api/perf-metrics/detail?name=/api/foo&dimension=path", nil)
		require.Equal(t, http.StatusInternalServerError, w.Code)
		resp := perfDecode(t, w)
		require.Equal(t, "INTERNAL_ERROR", resp.ErrorCode)
	})
}

func TestPerfGetHourlySummary(t *testing.T) {
	// DB 不可达 → 上游错误映射为 500 INTERNAL_ERROR
	w := perfRequest(newPerfRouter(t, newPerfSvc(t)), http.MethodGet, "/api/perf-metrics/hourly", nil)
	require.Equal(t, http.StatusInternalServerError, w.Code)
	resp := perfDecode(t, w)
	require.Equal(t, "INTERNAL_ERROR", resp.ErrorCode)
}

func TestPerfListPaths(t *testing.T) {
	// DB 不可达 → 上游错误映射为 500
	w := perfRequest(newPerfRouter(t, newPerfSvc(t)), http.MethodGet, "/admin/perf-metrics/paths", nil)
	require.Equal(t, http.StatusInternalServerError, w.Code)
	resp := perfDecode(t, w)
	require.Equal(t, "INTERNAL_ERROR", resp.ErrorCode)
}

func TestPerfCreatePath(t *testing.T) {
	t.Run("非法 JSON 返回 400", func(t *testing.T) {
		w := perfRequest(newPerfRouter(t, newPerfSvc(t)), http.MethodPost, "/admin/perf-metrics/paths", []byte("{bad"))
		require.Equal(t, http.StatusBadRequest, w.Code)
		resp := perfDecode(t, w)
		require.Equal(t, "INVALID_PARAM", resp.ErrorCode)
	})

	t.Run("缺少 path 返回 400", func(t *testing.T) {
		w := perfRequest(newPerfRouter(t, newPerfSvc(t)), http.MethodPost, "/admin/perf-metrics/paths", []byte(`{}`))
		require.Equal(t, http.StatusBadRequest, w.Code)
		resp := perfDecode(t, w)
		require.Equal(t, "INVALID_PARAM", resp.ErrorCode)
	})

	t.Run("参数合法但 DB 不可达映射为 500", func(t *testing.T) {
		w := perfRequest(newPerfRouter(t, newPerfSvc(t)), http.MethodPost, "/admin/perf-metrics/paths", []byte(`{"path":"/api/foo"}`))
		require.Equal(t, http.StatusInternalServerError, w.Code)
		resp := perfDecode(t, w)
		require.Equal(t, "INTERNAL_ERROR", resp.ErrorCode)
	})
}

func TestPerfUpdatePath(t *testing.T) {
	t.Run("无效 id 返回 400", func(t *testing.T) {
		w := perfRequest(newPerfRouter(t, newPerfSvc(t)), http.MethodPut, "/admin/perf-metrics/paths/abc", []byte(`{"path":"/api/foo"}`))
		require.Equal(t, http.StatusBadRequest, w.Code)
		resp := perfDecode(t, w)
		require.Equal(t, "INVALID_PARAM", resp.ErrorCode)
	})

	t.Run("非法 JSON 返回 400", func(t *testing.T) {
		w := perfRequest(newPerfRouter(t, newPerfSvc(t)), http.MethodPut, "/admin/perf-metrics/paths/1", []byte("{bad"))
		require.Equal(t, http.StatusBadRequest, w.Code)
		resp := perfDecode(t, w)
		require.Equal(t, "INVALID_PARAM", resp.ErrorCode)
	})

	t.Run("参数合法但 DB 不可达映射为 500", func(t *testing.T) {
		w := perfRequest(newPerfRouter(t, newPerfSvc(t)), http.MethodPut, "/admin/perf-metrics/paths/1", []byte(`{"path":"/api/foo"}`))
		require.Equal(t, http.StatusInternalServerError, w.Code)
		resp := perfDecode(t, w)
		require.Equal(t, "INTERNAL_ERROR", resp.ErrorCode)
	})
}

func TestPerfDeletePath(t *testing.T) {
	t.Run("无效 id 返回 400", func(t *testing.T) {
		w := perfRequest(newPerfRouter(t, newPerfSvc(t)), http.MethodDelete, "/admin/perf-metrics/paths/abc", nil)
		require.Equal(t, http.StatusBadRequest, w.Code)
		resp := perfDecode(t, w)
		require.Equal(t, "INVALID_PARAM", resp.ErrorCode)
	})

	t.Run("参数合法但 DB 不可达映射为 500", func(t *testing.T) {
		w := perfRequest(newPerfRouter(t, newPerfSvc(t)), http.MethodDelete, "/admin/perf-metrics/paths/1", nil)
		require.Equal(t, http.StatusInternalServerError, w.Code)
		resp := perfDecode(t, w)
		require.Equal(t, "INTERNAL_ERROR", resp.ErrorCode)
	})
}
