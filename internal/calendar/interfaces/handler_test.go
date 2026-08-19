package interfaces

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/calendar/application"
	"github.com/domye/campus/pkg/response"
	calendarDB "github.com/domye/campus/storage/database/calendar"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// TestMain 初始化配置：AdminAuth/PublicRateLimit 中间件依赖 config.GetConfig()。
func TestMain(m *testing.M) {
	config.SetForTesting(config.Config{
		Auth: config.AuthConfig{AdminSecret: "unit-test-admin-secret", JWTSecret: "unit-test-jwt-secret"},
		RateLimit: config.RateLimitConfig{
			API:    config.RateLimitBucketConfig{Rate: 1000, Burst: 1000},
			Public: config.RateLimitBucketConfig{Rate: 1000, Burst: 1000},
			Auth:   config.RateLimitBucketConfig{Rate: 1000, Burst: 1000},
		},
	})
	m.Run()
}

// stubDB 校历仓储替身：嵌入接口，仅覆盖测试用到的方法。
type stubDB struct {
	calendarDB.RepoInterface

	events    []calendarDB.CalendarEvent
	listErr   error
	saved     *calendarDB.CalendarEvent
	saveErr   error
	deletedID int
	deleteErr error
}

func (s *stubDB) ListPublished(_ context.Context) ([]calendarDB.CalendarEvent, error) {
	return s.events, s.listErr
}
func (s *stubDB) AdminList(_ context.Context) ([]calendarDB.CalendarEvent, error) {
	return s.events, s.listErr
}
func (s *stubDB) Save(_ context.Context, row *calendarDB.CalendarEvent) error {
	s.saved = row
	return s.saveErr
}
func (s *stubDB) Delete(_ context.Context, id int) error {
	s.deletedID = id
	return s.deleteErr
}

func newCalendarHandler(db *stubDB) *Handler {
	if db == nil {
		db = &stubDB{}
	}
	return NewHandler(application.NewService(db))
}

func newCalendarRouter(h *Handler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	RegisterRoutes(h)(r)
	return r
}

func calendarRequest(r *gin.Engine, method, path string, body any, admin bool) *httptest.ResponseRecorder {
	var reader io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if admin {
		req.Header.Set("Authorization", "Bearer unit-test-admin-secret")
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func calendarDecode(t *testing.T, w *httptest.ResponseRecorder) response.Response {
	t.Helper()
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	return resp
}

func TestCalendarRegisterRoutes(t *testing.T) {
	r := newCalendarRouter(newCalendarHandler(nil))
	var paths []string
	for _, rt := range r.Routes() {
		paths = append(paths, rt.Method+" "+rt.Path)
	}
	for _, want := range []string{
		"GET /calendar",
		"GET /admin/calendar",
		"POST /admin/calendar",
		"PUT /admin/calendar/:id",
		"DELETE /admin/calendar/:id",
	} {
		require.Contains(t, paths, want, "缺失路由")
	}
}

func TestListPublished(t *testing.T) {
	h := newCalendarHandler(&stubDB{events: []calendarDB.CalendarEvent{
		{ID: 1, Title: "开学", StartDate: "2025-08-31", EndDate: "2025-08-31", Status: "published"},
	}})
	r := newCalendarRouter(h)
	w := calendarRequest(r, "GET", "/calendar", nil, false)
	require.Equal(t, http.StatusOK, w.Code)
	resp := calendarDecode(t, w)
	rows, ok := resp.Data.([]any)
	require.True(t, ok, "公开接口应返回数组")
	require.Len(t, rows, 1)
}

func TestAdminSave_InvalidParam(t *testing.T) {
	h := newCalendarHandler(&stubDB{})
	r := newCalendarRouter(h)
	// 结束日期早于开始日期
	w := calendarRequest(r, "POST", "/admin/calendar", map[string]any{
		"title": "x", "start_date": "2025-10-01", "end_date": "2025-09-01",
	}, true)
	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAdminSave_OK(t *testing.T) {
	db := &stubDB{}
	h := newCalendarHandler(db)
	r := newCalendarRouter(h)
	w := calendarRequest(r, "POST", "/admin/calendar", map[string]any{
		"title": "校运动会", "start_date": "2025-10-21", "end_date": "2025-10-23", "status": "published",
	}, true)
	require.Equal(t, http.StatusOK, w.Code)
	require.NotNil(t, db.saved)
	require.Equal(t, "校运动会", db.saved.Title)
	require.Equal(t, "published", db.saved.Status)
}

func TestAdminDelete_InvalidID(t *testing.T) {
	h := newCalendarHandler(&stubDB{})
	r := newCalendarRouter(h)
	w := calendarRequest(r, "DELETE", "/admin/calendar/abc", nil, true)
	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAdminDelete_OK(t *testing.T) {
	h := newCalendarHandler(&stubDB{})
	r := newCalendarRouter(h)
	w := calendarRequest(r, "DELETE", "/admin/calendar/5", nil, true)
	require.Equal(t, http.StatusOK, w.Code)
}
