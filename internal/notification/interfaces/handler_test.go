package interfaces

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/notification/application"
	"github.com/domye/campus/pkg/response"
	notificationDB "github.com/domye/campus/storage/database/notification"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// 测试用管理后台密钥，与 TestMain 中 config.Auth.AdminSecret 保持一致。
const testAdminSecret = "unit-test-admin-secret"

// TestMain 初始化配置：AdminAuth/APIRateLimit 中间件依赖 config.GetConfig()。
func TestMain(m *testing.M) {
	config.SetForTesting(config.Config{
		Auth: config.AuthConfig{AdminSecret: testAdminSecret, JWTSecret: "unit-test-jwt-secret"},
		RateLimit: config.RateLimitConfig{
			API:    config.RateLimitBucketConfig{Rate: 1000, Burst: 1000},
			Public: config.RateLimitBucketConfig{Rate: 1000, Burst: 1000},
			Auth:   config.RateLimitBucketConfig{Rate: 1000, Burst: 1000},
		},
	})
	m.Run()
}

// errCacheMiss 触发 Service 缓存 miss 分支，强制走 DB 查询。
var errCacheMiss = errors.New("cache miss")

// stubNotifDB 通知公告 DB 仓储替身：每个方法可独立配置返回值。
type stubNotifDB struct {
	latest     *notificationDB.Notification
	latestErr  error
	createErr  error
	getByID    *notificationDB.Notification
	getByIDErr error
	updateErr  error
	deleteErr  error
	countTotal int64
	countErr   error
	listRows   []notificationDB.Notification
	listErr    error
}

func (s *stubNotifDB) Create(_ context.Context, _ *notificationDB.Notification) error { return s.createErr }
func (s *stubNotifDB) GetByID(_ context.Context, _ int) (*notificationDB.Notification, error) {
	return s.getByID, s.getByIDErr
}
func (s *stubNotifDB) Update(_ context.Context, _ *notificationDB.Notification) error { return s.updateErr }
func (s *stubNotifDB) Delete(_ context.Context, _ int) error                          { return s.deleteErr }
func (s *stubNotifDB) Count(_ context.Context, _ string) (int64, error) {
	return s.countTotal, s.countErr
}
func (s *stubNotifDB) List(_ context.Context, _ string, _, _ int) ([]notificationDB.Notification, error) {
	return s.listRows, s.listErr
}
func (s *stubNotifDB) GetLatestPublished(_ context.Context) (*notificationDB.Notification, error) {
	return s.latest, s.latestErr
}
func (s *stubNotifDB) GetLatestPublishedSince(_ context.Context, _ time.Time) (*notificationDB.Notification, error) {
	return s.latest, s.latestErr
}

// stubNotifCache 通知缓存仓储替身：GetLatest 默认返回 miss，强制 Service 走 DB。
type stubNotifCache struct {
	getErr error
	setErr error
	delErr error
}

func (s *stubNotifCache) SetLatest(_ context.Context, _ any, _ time.Duration) error { return s.setErr }
func (s *stubNotifCache) GetLatest(_ context.Context, _ any) error                  { return s.getErr }
func (s *stubNotifCache) DelLatest(_ context.Context) error                         { return s.delErr }

// newNotifService 用替身构造真实 Service 并注入 Handler。
func newNotifHandler(db *stubNotifDB, cache *stubNotifCache) *Handler {
	if db == nil {
		db = &stubNotifDB{}
	}
	if cache == nil {
		cache = &stubNotifCache{getErr: errCacheMiss}
	}
	return NewHandler(application.NewService(db, cache))
}

// newNotifRouter 通过 RegisterRoutes 注册路由（含限流/AdminAuth 中间件）。
func newNotifRouter(h *Handler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	RegisterRoutes(h)(r)
	return r
}

// doRequest 发送请求并返回响应记录器。
func doRequest(r *gin.Engine, method, path string, body any, bearer string) *httptest.ResponseRecorder {
	var reader io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// decodeResp 解析统一响应结构。
func decodeResp(t *testing.T, w *httptest.ResponseRecorder) response.Response {
	t.Helper()
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	return resp
}

// adminBearer 返回管理后台认证头值。
func adminBearer() string { return "Bearer " + testAdminSecret }

func TestNotificationRegisterRoutes(t *testing.T) {
	h := newNotifHandler(nil, nil)
	r := newNotifRouter(h)

	want := []struct{ method, path string }{
		{http.MethodGet, "/notification/latest"},
		{http.MethodGet, "/admin/notification"},
		{http.MethodPost, "/admin/notification"},
		{http.MethodPut, "/admin/notification/:id"},
		{http.MethodDelete, "/admin/notification/:id"},
	}
	for _, rt := range r.Routes() {
		for _, w := range want {
			if rt.Method == w.method && rt.Path == w.path {
				t.Logf("路由已注册: %s %s", rt.Method, rt.Path)
			}
		}
	}
	require.Len(t, r.Routes(), len(want))
}

func TestNotificationAdminAuthRequired(t *testing.T) {
	h := newNotifHandler(nil, nil)
	r := newNotifRouter(h)

	// 缺少管理后台认证 → 401
	w := doRequest(r, http.MethodGet, "/admin/notification", nil, "")
	require.Equal(t, http.StatusUnauthorized, w.Code)
	resp := decodeResp(t, w)
	require.Equal(t, http.StatusUnauthorized, resp.Code)
	require.Equal(t, "UNAUTHORIZED", resp.ErrorCode)
}

func TestNotificationGetLatest(t *testing.T) {
	t.Run("成功返回最新通知", func(t *testing.T) {
		db := &stubNotifDB{latest: &notificationDB.Notification{ID: 1, Title: "公告", Content: "内容"}}
		h := newNotifHandler(db, nil)
		w := doRequest(newNotifRouter(h), http.MethodGet, "/notification/latest", nil, "")
		require.Equal(t, http.StatusOK, w.Code)
		resp := decodeResp(t, w)
		require.Equal(t, 200, resp.Code)
		require.NotNil(t, resp.Data)
	})

	t.Run("DB 故障映射为 500 DB_ERROR", func(t *testing.T) {
		db := &stubNotifDB{latestErr: errors.New("db down")}
		h := newNotifHandler(db, nil)
		w := doRequest(newNotifRouter(h), http.MethodGet, "/notification/latest", nil, "")
		require.Equal(t, http.StatusInternalServerError, w.Code)
		resp := decodeResp(t, w)
		require.Equal(t, "DB_ERROR", resp.ErrorCode)
	})
}

func TestNotificationList(t *testing.T) {
	t.Run("成功返回分页列表", func(t *testing.T) {
		db := &stubNotifDB{countTotal: 1, listRows: []notificationDB.Notification{{ID: 1, Title: "公告"}}}
		h := newNotifHandler(db, nil)
		w := doRequest(newNotifRouter(h), http.MethodGet, "/admin/notification?status=published", nil, testAdminSecret)
		require.Equal(t, http.StatusOK, w.Code)
		resp := decodeResp(t, w)
		require.Equal(t, 200, resp.Code)
		require.NotNil(t, resp.Data)
	})

	t.Run("DB 故障映射为 500 DB_ERROR", func(t *testing.T) {
		db := &stubNotifDB{countErr: errors.New("db down")}
		h := newNotifHandler(db, nil)
		w := doRequest(newNotifRouter(h), http.MethodGet, "/admin/notification", nil, testAdminSecret)
		require.Equal(t, http.StatusInternalServerError, w.Code)
		resp := decodeResp(t, w)
		require.Equal(t, "DB_ERROR", resp.ErrorCode)
	})
}

func TestNotificationCreate(t *testing.T) {
	validBody := map[string]any{"title": "公告", "content": "内容", "status": "draft"}

	t.Run("标题为空返回 400", func(t *testing.T) {
		h := newNotifHandler(nil, nil)
		w := doRequest(newNotifRouter(h), http.MethodPost, "/admin/notification", map[string]any{"content": "内容"}, testAdminSecret)
		require.Equal(t, http.StatusBadRequest, w.Code)
		resp := decodeResp(t, w)
		require.Equal(t, "INVALID_PARAM", resp.ErrorCode)
	})

	t.Run("内容为空返回 400", func(t *testing.T) {
		h := newNotifHandler(nil, nil)
		w := doRequest(newNotifRouter(h), http.MethodPost, "/admin/notification", map[string]any{"title": "公告"}, testAdminSecret)
		require.Equal(t, http.StatusBadRequest, w.Code)
		resp := decodeResp(t, w)
		require.Equal(t, "INVALID_PARAM", resp.ErrorCode)
	})

	t.Run("非法 JSON 返回 400", func(t *testing.T) {
		h := newNotifHandler(nil, nil)
		r := newNotifRouter(h)
		req := httptest.NewRequest(http.MethodPost, "/admin/notification", bytes.NewBufferString("{bad"))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", adminBearer())
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		require.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("成功返回 200", func(t *testing.T) {
		h := newNotifHandler(nil, nil)
		w := doRequest(newNotifRouter(h), http.MethodPost, "/admin/notification", validBody, testAdminSecret)
		require.Equal(t, http.StatusOK, w.Code)
		resp := decodeResp(t, w)
		require.Equal(t, 200, resp.Code)
		require.NotNil(t, resp.Data)
	})

	t.Run("DB 故障映射为 500 DB_ERROR", func(t *testing.T) {
		h := newNotifHandler(&stubNotifDB{createErr: errors.New("db down")}, nil)
		w := doRequest(newNotifRouter(h), http.MethodPost, "/admin/notification", validBody, testAdminSecret)
		require.Equal(t, http.StatusInternalServerError, w.Code)
		resp := decodeResp(t, w)
		require.Equal(t, "DB_ERROR", resp.ErrorCode)
	})
}

func TestNotificationUpdate(t *testing.T) {
	validBody := map[string]any{"title": "公告", "content": "内容"}

	t.Run("无效 ID 返回 400", func(t *testing.T) {
		h := newNotifHandler(nil, nil)
		w := doRequest(newNotifRouter(h), http.MethodPut, "/admin/notification/abc", validBody, testAdminSecret)
		require.Equal(t, http.StatusBadRequest, w.Code)
		resp := decodeResp(t, w)
		require.Equal(t, "INVALID_PARAM", resp.ErrorCode)
	})

	t.Run("成功返回 200", func(t *testing.T) {
		db := &stubNotifDB{getByID: &notificationDB.Notification{ID: 1, Title: "旧", Content: "旧"}}
		h := newNotifHandler(db, nil)
		w := doRequest(newNotifRouter(h), http.MethodPut, "/admin/notification/1", validBody, testAdminSecret)
		require.Equal(t, http.StatusOK, w.Code)
		resp := decodeResp(t, w)
		require.Equal(t, 200, resp.Code)
	})

	t.Run("DB 故障映射为 500 DB_ERROR", func(t *testing.T) {
		db := &stubNotifDB{getByIDErr: errors.New("db down")}
		h := newNotifHandler(db, nil)
		w := doRequest(newNotifRouter(h), http.MethodPut, "/admin/notification/1", validBody, testAdminSecret)
		require.Equal(t, http.StatusInternalServerError, w.Code)
		resp := decodeResp(t, w)
		require.Equal(t, "DB_ERROR", resp.ErrorCode)
	})
}

func TestNotificationDelete(t *testing.T) {
	t.Run("无效 ID 返回 400", func(t *testing.T) {
		h := newNotifHandler(nil, nil)
		w := doRequest(newNotifRouter(h), http.MethodDelete, "/admin/notification/0", nil, testAdminSecret)
		require.Equal(t, http.StatusBadRequest, w.Code)
		resp := decodeResp(t, w)
		require.Equal(t, "INVALID_PARAM", resp.ErrorCode)
	})

	t.Run("成功返回 200", func(t *testing.T) {
		h := newNotifHandler(nil, nil)
		w := doRequest(newNotifRouter(h), http.MethodDelete, "/admin/notification/1", nil, testAdminSecret)
		require.Equal(t, http.StatusOK, w.Code)
		resp := decodeResp(t, w)
		require.Equal(t, 200, resp.Code)
	})

	t.Run("DB 故障映射为 500 DB_ERROR", func(t *testing.T) {
		h := newNotifHandler(&stubNotifDB{deleteErr: errors.New("db down")}, nil)
		w := doRequest(newNotifRouter(h), http.MethodDelete, "/admin/notification/1", nil, testAdminSecret)
		require.Equal(t, http.StatusInternalServerError, w.Code)
		resp := decodeResp(t, w)
		require.Equal(t, "DB_ERROR", resp.ErrorCode)
	})
}
