package interfaces

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/status/application"
	"github.com/domye/campus/pkg/response"
	logDB "github.com/domye/campus/storage/database/log"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// TestMain 初始化配置：AdminAuth 中间件依赖 config.GetConfig()。
func TestMain(m *testing.M) {
	config.SetForTesting(config.Config{
		Auth: config.AuthConfig{AdminSecret: "unit-test-admin-secret", JWTSecret: "unit-test-jwt-secret"},
	})
	m.Run()
}

// stubLogRepo 日志仓储替身：ListLoginLogs/ListOperationLogs 可独立配置返回值。
type stubLogRepo struct {
	loginTotal    int64
	loginLogs     []logDB.LoginLog
	loginErr      error
	opTotal       int64
	opLogs        []logDB.OperationLog
	opErr         error
	deleteTblErr  error
	deleteTypeErr error
}

func (s *stubLogRepo) ListLoginLogs(_ context.Context, _ logDB.LoginLogFilter, _, _ int) (int64, []logDB.LoginLog, error) {
	return s.loginTotal, s.loginLogs, s.loginErr
}

func (s *stubLogRepo) ListOperationLogs(_ context.Context, _ logDB.OperationLogFilter, _, _ int) (int64, []logDB.OperationLog, error) {
	return s.opTotal, s.opLogs, s.opErr
}

func (s *stubLogRepo) BatchDeleteTable(_ context.Context, _ string, _ time.Time) error {
	return s.deleteTblErr
}

func (s *stubLogRepo) BatchDeleteByType(_ context.Context, _ string, _ int, _ time.Time) error {
	return s.deleteTypeErr
}

// newStatusHandler 用替身构造真实 Service 并注入 Handler。
func newStatusHandler(repo *stubLogRepo) *Handler {
	if repo == nil {
		repo = &stubLogRepo{}
	}
	return NewHandler(application.NewService(repo))
}

// newStatusRouter 通过 RegisterRoutes 注册路由（含 AdminAuth 中间件）。
func newStatusRouter(h *Handler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	RegisterRoutes(h)(r)
	return r
}

func statusRequest(r *gin.Engine, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer unit-test-admin-secret")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func statusDecode(t *testing.T, w *httptest.ResponseRecorder) response.Response {
	t.Helper()
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	return resp
}

func TestStatusRegisterRoutes(t *testing.T) {
	r := newStatusRouter(newStatusHandler(nil))
	require.Len(t, r.Routes(), 2)

	var paths []string
	for _, rt := range r.Routes() {
		paths = append(paths, rt.Method+" "+rt.Path)
	}
	require.Contains(t, paths, "GET /admin/status/login-logs")
	require.Contains(t, paths, "GET /admin/status/operation-logs")
}

func TestStatusAdminAuthRequired(t *testing.T) {
	r := newStatusRouter(newStatusHandler(nil))
	req := httptest.NewRequest(http.MethodGet, "/admin/status/login-logs", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestStatusGetLoginLogs(t *testing.T) {
	t.Run("成功返回分页日志", func(t *testing.T) {
		repo := &stubLogRepo{
			loginTotal: 1,
			loginLogs:  []logDB.LoginLog{{ID: 1, UserID: "42", Username: "alice"}},
		}
		w := statusRequest(newStatusRouter(newStatusHandler(repo)), "/admin/status/login-logs?success=1")
		require.Equal(t, http.StatusOK, w.Code)
		resp := statusDecode(t, w)
		require.Equal(t, 200, resp.Code)
		require.NotNil(t, resp.Data)
	})

	t.Run("DB 故障映射为 500 INTERNAL_ERROR", func(t *testing.T) {
		repo := &stubLogRepo{loginErr: errors.New("db down")}
		w := statusRequest(newStatusRouter(newStatusHandler(repo)), "/admin/status/login-logs")
		require.Equal(t, http.StatusInternalServerError, w.Code)
		resp := statusDecode(t, w)
		require.Equal(t, "INTERNAL_ERROR", resp.ErrorCode)
	})
}

func TestStatusGetOperationLogs(t *testing.T) {
	t.Run("成功返回分页日志", func(t *testing.T) {
		repo := &stubLogRepo{
			opTotal: 1,
			opLogs:  []logDB.OperationLog{{ID: 1, UserID: "42", Action: "login"}},
		}
		w := statusRequest(newStatusRouter(newStatusHandler(repo)), "/admin/status/operation-logs")
		require.Equal(t, http.StatusOK, w.Code)
		resp := statusDecode(t, w)
		require.Equal(t, 200, resp.Code)
		require.NotNil(t, resp.Data)
	})

	t.Run("DB 故障映射为 500 INTERNAL_ERROR", func(t *testing.T) {
		repo := &stubLogRepo{opErr: errors.New("db down")}
		w := statusRequest(newStatusRouter(newStatusHandler(repo)), "/admin/status/operation-logs")
		require.Equal(t, http.StatusInternalServerError, w.Code)
		resp := statusDecode(t, w)
		require.Equal(t, "INTERNAL_ERROR", resp.ErrorCode)
	})
}
