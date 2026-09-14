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
	"github.com/domye/campus/internal/campusmap/application"
	"github.com/domye/campus/pkg/dbutil"
	"github.com/domye/campus/pkg/response"
	campusmapDB "github.com/domye/campus/storage/database/campusmap"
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

// errCacheMiss 触发 Service 缓存 miss 分支，强制走 DB 查询。
var errCacheMiss = errors.New("cache miss")

// stubMapDB 校园地图 DB 仓储替身：每个方法可独立配置返回值。
type stubMapDB struct {
	categories        []campusmapDB.Category
	listCategoriesErr error
	saveCategoryErr   error
	deleteCategoryErr error
	placesTotal       int64
	places            []campusmapDB.Place
	listPlacesErr     error
	place             *campusmapDB.Place
	getPlaceErr       error
	savePlaceErr      error
	deletePlaceErr    error
	trending          []campusmapDB.Place
	trendingErr       error
}

func (s *stubMapDB) ListCategories(_ context.Context, _ bool) ([]campusmapDB.Category, error) {
	return s.categories, s.listCategoriesErr
}
func (s *stubMapDB) SaveCategory(_ context.Context, _ *campusmapDB.Category) error {
	return s.saveCategoryErr
}
func (s *stubMapDB) DeleteCategory(_ context.Context, _ int) error { return s.deleteCategoryErr }
func (s *stubMapDB) ListPlaces(_ context.Context, _ campusmapDB.PlaceFilter) (int64, []campusmapDB.Place, error) {
	return s.placesTotal, s.places, s.listPlacesErr
}
func (s *stubMapDB) GetPlace(_ context.Context, _ int, _ bool) (*campusmapDB.Place, error) {
	return s.place, s.getPlaceErr
}
func (s *stubMapDB) SavePlace(_ context.Context, _ *campusmapDB.Place) error { return s.savePlaceErr }
func (s *stubMapDB) DeletePlace(_ context.Context, _ int) error              { return s.deletePlaceErr }
func (s *stubMapDB) Trending(_ context.Context, _, _ int) ([]campusmapDB.Place, error) {
	return s.trending, s.trendingErr
}

// stubMapCache 校园地图缓存仓储替身：GetXxx 默认 miss，强制 Service 走 DB。
type stubMapCache struct {
	getErr error
	setErr error
	invErr error
}

func (s *stubMapCache) SetBootstrap(_ context.Context, _ any, _ time.Duration) error { return s.setErr }
func (s *stubMapCache) GetBootstrap(_ context.Context, _ any) error                  { return s.getErr }
func (s *stubMapCache) SetPlaces(_ context.Context, _ string, _ any, _ time.Duration) error {
	return s.setErr
}
func (s *stubMapCache) GetPlaces(_ context.Context, _ string, _ any) error { return s.getErr }
func (s *stubMapCache) SetPlace(_ context.Context, _ int, _ any, _ time.Duration) error {
	return s.setErr
}
func (s *stubMapCache) GetPlace(_ context.Context, _ int, _ any) error { return s.getErr }
func (s *stubMapCache) SetTrending(_ context.Context, _ int, _ any, _ time.Duration) error {
	return s.setErr
}
func (s *stubMapCache) GetTrending(_ context.Context, _ int, _ any) error { return s.getErr }
func (s *stubMapCache) InvalidateByPrefix(_ context.Context, _ string) error {
	return s.invErr
}

// newMapHandler 用替身构造真实 Service 并注入 Handler。
func newMapHandler(db *stubMapDB, cache *stubMapCache) *Handler {
	if db == nil {
		db = &stubMapDB{}
	}
	if cache == nil {
		cache = &stubMapCache{getErr: errCacheMiss}
	}
	return NewHandler(application.NewService(db, cache))
}

// newMapRouter 通过 RegisterRoutes 注册路由（含限流/AdminAuth 中间件）。
func newMapRouter(h *Handler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	RegisterRoutes(h)(r)
	return r
}

func mapRequest(r *gin.Engine, method, path string, body any, admin bool) *httptest.ResponseRecorder {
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

func mapDecode(t *testing.T, w *httptest.ResponseRecorder) response.Response {
	t.Helper()
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	return resp
}

func TestCampusmapRegisterRoutes(t *testing.T) {
	r := newMapRouter(newMapHandler(nil, nil))
	require.Len(t, r.Routes(), 13)

	var paths []string
	for _, rt := range r.Routes() {
		paths = append(paths, rt.Method+" "+rt.Path)
	}
	for _, want := range []string{
		"GET /campus-map/bootstrap",
		"GET /campus-map/places",
		"GET /campus-map/places/:id",
		"GET /campus-map/trending",
		"GET /admin/campus-map/categories",
		"POST /admin/campus-map/categories",
		"PUT /admin/campus-map/categories/:id",
		"DELETE /admin/campus-map/categories/:id",
		"GET /admin/campus-map/places",
		"GET /admin/campus-map/places/:id",
		"POST /admin/campus-map/places",
		"PUT /admin/campus-map/places/:id",
		"DELETE /admin/campus-map/places/:id",
	} {
		require.Contains(t, paths, want)
	}
}

func TestCampusmapAdminAuthRequired(t *testing.T) {
	r := newMapRouter(newMapHandler(nil, nil))
	w := mapRequest(r, http.MethodGet, "/admin/campus-map/places", nil, false)
	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestCampusmapBootstrap(t *testing.T) {
	t.Run("成功返回初始化数据", func(t *testing.T) {
		db := &stubMapDB{categories: []campusmapDB.Category{{ID: 1, Name: "食堂"}}}
		w := mapRequest(newMapRouter(newMapHandler(db, nil)), http.MethodGet, "/campus-map/bootstrap", nil, false)
		require.Equal(t, http.StatusOK, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, 200, resp.Code)
		require.NotNil(t, resp.Data)
	})

	t.Run("DB 故障映射为 500 DB_ERROR", func(t *testing.T) {
		db := &stubMapDB{listCategoriesErr: errors.New("db down")}
		w := mapRequest(newMapRouter(newMapHandler(db, nil)), http.MethodGet, "/campus-map/bootstrap", nil, false)
		require.Equal(t, http.StatusInternalServerError, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, "DB_ERROR", resp.ErrorCode)
	})
}

func TestCampusmapListPlaces(t *testing.T) {
	t.Run("成功返回分页地点", func(t *testing.T) {
		db := &stubMapDB{placesTotal: 1, places: []campusmapDB.Place{{ID: 1, Name: "图书馆"}}}
		w := mapRequest(newMapRouter(newMapHandler(db, nil)), http.MethodGet, "/campus-map/places", nil, false)
		require.Equal(t, http.StatusOK, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, 200, resp.Code)
		require.NotNil(t, resp.Data)
	})

	t.Run("DB 故障映射为 500 DB_ERROR", func(t *testing.T) {
		db := &stubMapDB{listPlacesErr: errors.New("db down")}
		w := mapRequest(newMapRouter(newMapHandler(db, nil)), http.MethodGet, "/campus-map/places", nil, false)
		require.Equal(t, http.StatusInternalServerError, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, "DB_ERROR", resp.ErrorCode)
	})
}

func TestCampusmapGetPlace(t *testing.T) {
	t.Run("无效 ID 返回 400", func(t *testing.T) {
		w := mapRequest(newMapRouter(newMapHandler(nil, nil)), http.MethodGet, "/campus-map/places/abc", nil, false)
		require.Equal(t, http.StatusBadRequest, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, "INVALID_PARAM", resp.ErrorCode)
	})

	t.Run("成功返回地点详情", func(t *testing.T) {
		db := &stubMapDB{place: &campusmapDB.Place{ID: 1, Name: "图书馆"}}
		w := mapRequest(newMapRouter(newMapHandler(db, nil)), http.MethodGet, "/campus-map/places/1", nil, false)
		require.Equal(t, http.StatusOK, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, 200, resp.Code)
	})

	t.Run("不存在映射为 404 NOT_FOUND", func(t *testing.T) {
		db := &stubMapDB{getPlaceErr: dbutil.ErrNotFound}
		w := mapRequest(newMapRouter(newMapHandler(db, nil)), http.MethodGet, "/campus-map/places/1", nil, false)
		require.Equal(t, http.StatusNotFound, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, "NOT_FOUND", resp.ErrorCode)
	})

	t.Run("查询故障不得伪装成 404", func(t *testing.T) {
		db := &stubMapDB{getPlaceErr: errors.New("db down")}
		w := mapRequest(newMapRouter(newMapHandler(db, nil)), http.MethodGet, "/campus-map/places/1", nil, false)
		require.Equal(t, http.StatusInternalServerError, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, "DB_ERROR", resp.ErrorCode)
	})
}

func TestCampusmapTrending(t *testing.T) {
	t.Run("成功返回热门地点", func(t *testing.T) {
		db := &stubMapDB{trending: []campusmapDB.Place{{ID: 1, Name: "食堂"}}}
		w := mapRequest(newMapRouter(newMapHandler(db, nil)), http.MethodGet, "/campus-map/trending", nil, false)
		require.Equal(t, http.StatusOK, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, 200, resp.Code)
	})

	t.Run("DB 故障映射为 500 DB_ERROR", func(t *testing.T) {
		db := &stubMapDB{trendingErr: errors.New("db down")}
		w := mapRequest(newMapRouter(newMapHandler(db, nil)), http.MethodGet, "/campus-map/trending", nil, false)
		require.Equal(t, http.StatusInternalServerError, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, "DB_ERROR", resp.ErrorCode)
	})
}

func TestCampusmapAdminListCategories(t *testing.T) {
	t.Run("成功返回分类列表", func(t *testing.T) {
		db := &stubMapDB{categories: []campusmapDB.Category{{ID: 1, Name: "食堂"}}}
		w := mapRequest(newMapRouter(newMapHandler(db, nil)), http.MethodGet, "/admin/campus-map/categories", nil, true)
		require.Equal(t, http.StatusOK, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, 200, resp.Code)
	})

	t.Run("DB 故障映射为 500 DB_ERROR", func(t *testing.T) {
		db := &stubMapDB{listCategoriesErr: errors.New("db down")}
		w := mapRequest(newMapRouter(newMapHandler(db, nil)), http.MethodGet, "/admin/campus-map/categories", nil, true)
		require.Equal(t, http.StatusInternalServerError, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, "DB_ERROR", resp.ErrorCode)
	})
}

func TestCampusmapAdminSaveCategory(t *testing.T) {
	t.Run("缺少名称返回 400", func(t *testing.T) {
		w := mapRequest(newMapRouter(newMapHandler(nil, nil)), http.MethodPost, "/admin/campus-map/categories", map[string]any{}, true)
		require.Equal(t, http.StatusBadRequest, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, "INVALID_PARAM", resp.ErrorCode)
	})

	t.Run("成功创建分类", func(t *testing.T) {
		w := mapRequest(newMapRouter(newMapHandler(nil, nil)), http.MethodPost, "/admin/campus-map/categories", map[string]any{"name": "食堂"}, true)
		require.Equal(t, http.StatusOK, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, 200, resp.Code)
	})

	t.Run("DB 故障映射为 500 DB_ERROR", func(t *testing.T) {
		db := &stubMapDB{saveCategoryErr: errors.New("db down")}
		w := mapRequest(newMapRouter(newMapHandler(db, nil)), http.MethodPost, "/admin/campus-map/categories", map[string]any{"name": "食堂"}, true)
		require.Equal(t, http.StatusInternalServerError, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, "DB_ERROR", resp.ErrorCode)
	})
}

func TestCampusmapAdminDeleteCategory(t *testing.T) {
	t.Run("无效 ID 返回 400", func(t *testing.T) {
		w := mapRequest(newMapRouter(newMapHandler(nil, nil)), http.MethodDelete, "/admin/campus-map/categories/abc", nil, true)
		require.Equal(t, http.StatusBadRequest, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, "INVALID_PARAM", resp.ErrorCode)
	})

	t.Run("成功删除分类", func(t *testing.T) {
		w := mapRequest(newMapRouter(newMapHandler(nil, nil)), http.MethodDelete, "/admin/campus-map/categories/1", nil, true)
		require.Equal(t, http.StatusOK, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, 200, resp.Code)
	})

	t.Run("DB 故障映射为 500 DB_ERROR", func(t *testing.T) {
		db := &stubMapDB{deleteCategoryErr: errors.New("db down")}
		w := mapRequest(newMapRouter(newMapHandler(db, nil)), http.MethodDelete, "/admin/campus-map/categories/1", nil, true)
		require.Equal(t, http.StatusInternalServerError, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, "DB_ERROR", resp.ErrorCode)
	})
}

func TestCampusmapAdminListPlaces(t *testing.T) {
	t.Run("成功返回分页地点", func(t *testing.T) {
		db := &stubMapDB{placesTotal: 1, places: []campusmapDB.Place{{ID: 1, Name: "图书馆"}}}
		w := mapRequest(newMapRouter(newMapHandler(db, nil)), http.MethodGet, "/admin/campus-map/places", nil, true)
		require.Equal(t, http.StatusOK, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, 200, resp.Code)
	})

	t.Run("DB 故障映射为 500 DB_ERROR", func(t *testing.T) {
		db := &stubMapDB{listPlacesErr: errors.New("db down")}
		w := mapRequest(newMapRouter(newMapHandler(db, nil)), http.MethodGet, "/admin/campus-map/places", nil, true)
		require.Equal(t, http.StatusInternalServerError, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, "DB_ERROR", resp.ErrorCode)
	})
}

func TestCampusmapAdminGetPlace(t *testing.T) {
	t.Run("无效 ID 返回 400", func(t *testing.T) {
		w := mapRequest(newMapRouter(newMapHandler(nil, nil)), http.MethodGet, "/admin/campus-map/places/abc", nil, true)
		require.Equal(t, http.StatusBadRequest, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, "INVALID_PARAM", resp.ErrorCode)
	})

	t.Run("成功返回地点详情", func(t *testing.T) {
		db := &stubMapDB{place: &campusmapDB.Place{ID: 1, Name: "图书馆"}}
		w := mapRequest(newMapRouter(newMapHandler(db, nil)), http.MethodGet, "/admin/campus-map/places/1", nil, true)
		require.Equal(t, http.StatusOK, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, 200, resp.Code)
	})

	t.Run("不存在映射为 404 NOT_FOUND", func(t *testing.T) {
		db := &stubMapDB{getPlaceErr: dbutil.ErrNotFound}
		w := mapRequest(newMapRouter(newMapHandler(db, nil)), http.MethodGet, "/admin/campus-map/places/1", nil, true)
		require.Equal(t, http.StatusNotFound, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, "NOT_FOUND", resp.ErrorCode)
	})
}

func TestCampusmapAdminSavePlace(t *testing.T) {
	validBody := map[string]any{"campus_id": 1, "category_id": 1, "name": "图书馆"}

	t.Run("缺少必填字段返回 400", func(t *testing.T) {
		w := mapRequest(newMapRouter(newMapHandler(nil, nil)), http.MethodPost, "/admin/campus-map/places", map[string]any{}, true)
		require.Equal(t, http.StatusBadRequest, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, "INVALID_PARAM", resp.ErrorCode)
	})

	t.Run("成功创建地点", func(t *testing.T) {
		w := mapRequest(newMapRouter(newMapHandler(nil, nil)), http.MethodPost, "/admin/campus-map/places", validBody, true)
		require.Equal(t, http.StatusOK, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, 200, resp.Code)
	})

	t.Run("DB 故障映射为 500 DB_ERROR", func(t *testing.T) {
		db := &stubMapDB{savePlaceErr: errors.New("db down")}
		w := mapRequest(newMapRouter(newMapHandler(db, nil)), http.MethodPost, "/admin/campus-map/places", validBody, true)
		require.Equal(t, http.StatusInternalServerError, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, "DB_ERROR", resp.ErrorCode)
	})
}

func TestCampusmapAdminDeletePlace(t *testing.T) {
	t.Run("无效 ID 返回 400", func(t *testing.T) {
		w := mapRequest(newMapRouter(newMapHandler(nil, nil)), http.MethodDelete, "/admin/campus-map/places/abc", nil, true)
		require.Equal(t, http.StatusBadRequest, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, "INVALID_PARAM", resp.ErrorCode)
	})

	t.Run("成功删除地点", func(t *testing.T) {
		w := mapRequest(newMapRouter(newMapHandler(nil, nil)), http.MethodDelete, "/admin/campus-map/places/1", nil, true)
		require.Equal(t, http.StatusOK, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, 200, resp.Code)
	})

	t.Run("DB 故障映射为 500 DB_ERROR", func(t *testing.T) {
		db := &stubMapDB{deletePlaceErr: errors.New("db down")}
		w := mapRequest(newMapRouter(newMapHandler(db, nil)), http.MethodDelete, "/admin/campus-map/places/1", nil, true)
		require.Equal(t, http.StatusInternalServerError, w.Code)
		resp := mapDecode(t, w)
		require.Equal(t, "DB_ERROR", resp.ErrorCode)
	})
}
