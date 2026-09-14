package interfaces

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/perf_metrics/application"
	"github.com/domye/campus/pkg/response"
	perfdb "github.com/domye/campus/storage/database/perf_metrics"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// perf_metrics 的 Service 仍依赖具体 *perfdb.Repo / *perfredis.Repo，interfaces 测试不构造真实 DB/Redis。
// 使用 sqlmock-backed GORM 让未声明 SQL 立即、确定性返回错误，从而覆盖参数校验(400)与
// DB 错误映射(500)，同时保证 Service 构造和请求处理都不会发起真实网络连接。

// newPerfSvc 构造一个 DB 查询必然立即失败的 Service（无真实 DB、无网络拨号）。
func newPerfSvc(t *testing.T) *application.Service {
	svc, _ := newPerfSvcWithMock(t)
	return svc
}

// newPerfSvcWithMock 同 newPerfSvc，但返回 sqlmock 以便声明确定性的 SQL 结果。
func newPerfSvcWithMock(t *testing.T) (*application.Service, sqlmock.Sqlmock) {
	t.Helper()
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	db, err := gorm.Open(gormpostgres.New(gormpostgres.Config{Conn: sqlDB}), &gorm.Config{
		DisableAutomaticPing: true,
	})
	require.NoError(t, err)
	return application.NewService(perfdb.NewRepo(db), nil, config.PerfMetricsConfig{BucketMinutes: 5}), mock
}

// newPerfRouter 通过 Provide 注册全部路由（adminAuth 用透传替身）。
func newPerfRouter(t *testing.T, svc *application.Service) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	Provide(svc, func(c *gin.Context) { c.Next() })(r)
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

	t.Run("受控路径不存在映射为 404", func(t *testing.T) {
		svc, mock := newPerfSvcWithMock(t)
		mock.ExpectQuery(`SELECT \* FROM "perf_monitored_paths" WHERE id = \$1`).
			WillReturnRows(sqlmock.NewRows([]string{"id"}))
		w := perfRequest(newPerfRouter(t, svc), http.MethodPut, "/admin/perf-metrics/paths/1", []byte(`{"path":"/api/foo"}`))
		require.Equal(t, http.StatusNotFound, w.Code)
		resp := perfDecode(t, w)
		require.Equal(t, "NOT_FOUND", resp.ErrorCode)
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
