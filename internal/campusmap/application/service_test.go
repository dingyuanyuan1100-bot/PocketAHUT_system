package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	campusmapDB "github.com/domye/campus/storage/database/campusmap"
	campusmapCache "github.com/domye/campus/storage/redis/campusmap"
)

// ---------- mock DB repo ----------

type mockDBRepo struct {
	campusmapDB.RepoInterface

	listCategoriesFn func(ctx context.Context, publishedOnly bool) ([]campusmapDB.Category, error)
	listPlacesFn     func(ctx context.Context, f campusmapDB.PlaceFilter) (int64, []campusmapDB.Place, error)
	getPlaceFn       func(ctx context.Context, id int, publishedOnly bool) (*campusmapDB.Place, error)
	saveCategoryFn   func(ctx context.Context, row *campusmapDB.Category) error
	deleteCategoryFn func(ctx context.Context, id int) error
	savePlaceFn      func(ctx context.Context, row *campusmapDB.Place) error
	deletePlaceFn    func(ctx context.Context, id int) error
	incrementViewsFn func(ctx context.Context, id int) error
	trendingFn       func(ctx context.Context, campusID, limit int) ([]campusmapDB.Place, error)
}

func (m *mockDBRepo) ListCategories(ctx context.Context, publishedOnly bool) ([]campusmapDB.Category, error) {
	return m.listCategoriesFn(ctx, publishedOnly)
}
func (m *mockDBRepo) ListPlaces(ctx context.Context, f campusmapDB.PlaceFilter) (int64, []campusmapDB.Place, error) {
	return m.listPlacesFn(ctx, f)
}
func (m *mockDBRepo) GetPlace(ctx context.Context, id int, publishedOnly bool) (*campusmapDB.Place, error) {
	return m.getPlaceFn(ctx, id, publishedOnly)
}
func (m *mockDBRepo) SaveCategory(ctx context.Context, row *campusmapDB.Category) error {
	return m.saveCategoryFn(ctx, row)
}
func (m *mockDBRepo) DeleteCategory(ctx context.Context, id int) error {
	return m.deleteCategoryFn(ctx, id)
}
func (m *mockDBRepo) SavePlace(ctx context.Context, row *campusmapDB.Place) error {
	return m.savePlaceFn(ctx, row)
}
func (m *mockDBRepo) DeletePlace(ctx context.Context, id int) error {
	return m.deletePlaceFn(ctx, id)
}
func (m *mockDBRepo) IncrementViews(ctx context.Context, id int) error {
	return m.incrementViewsFn(ctx, id)
}
func (m *mockDBRepo) Trending(ctx context.Context, campusID, limit int) ([]campusmapDB.Place, error) {
	return m.trendingFn(ctx, campusID, limit)
}

// ---------- mock cache repo ----------

type mockCacheRepo struct {
	campusmapCache.CacheRepoInterface

	getBootstrapFn    func(ctx context.Context, dest any) error
	setBootstrapFn    func(ctx context.Context, data any, ttl time.Duration) error
	getPlacesFn       func(ctx context.Context, paramsHash string, dest any) error
	setPlacesFn       func(ctx context.Context, paramsHash string, data any, ttl time.Duration) error
	getPlaceFn        func(ctx context.Context, id int, dest any) error
	setPlaceFn        func(ctx context.Context, id int, data any, ttl time.Duration) error
	getTrendingFn     func(ctx context.Context, campusID int, dest any) error
	setTrendingFn     func(ctx context.Context, campusID int, data any, ttl time.Duration) error
	invalidateByPrefixFn func(ctx context.Context, prefix string) error
}

func (m *mockCacheRepo) GetBootstrap(ctx context.Context, dest any) error {
	return m.getBootstrapFn(ctx, dest)
}
func (m *mockCacheRepo) SetBootstrap(ctx context.Context, data any, ttl time.Duration) error {
	return m.setBootstrapFn(ctx, data, ttl)
}
func (m *mockCacheRepo) GetPlaces(ctx context.Context, paramsHash string, dest any) error {
	return m.getPlacesFn(ctx, paramsHash, dest)
}
func (m *mockCacheRepo) SetPlaces(ctx context.Context, paramsHash string, data any, ttl time.Duration) error {
	return m.setPlacesFn(ctx, paramsHash, data, ttl)
}
func (m *mockCacheRepo) GetPlace(ctx context.Context, id int, dest any) error {
	return m.getPlaceFn(ctx, id, dest)
}
func (m *mockCacheRepo) SetPlace(ctx context.Context, id int, data any, ttl time.Duration) error {
	return m.setPlaceFn(ctx, id, data, ttl)
}
func (m *mockCacheRepo) GetTrending(ctx context.Context, campusID int, dest any) error {
	return m.getTrendingFn(ctx, campusID, dest)
}
func (m *mockCacheRepo) SetTrending(ctx context.Context, campusID int, data any, ttl time.Duration) error {
	return m.setTrendingFn(ctx, campusID, data, ttl)
}
func (m *mockCacheRepo) InvalidateByPrefix(ctx context.Context, prefix string) error {
	return m.invalidateByPrefixFn(ctx, prefix)
}

// ---------- 辅助函数 ----------

func testPlace(id int, name string) campusmapDB.Place {
	return campusmapDB.Place{
		ID:         id,
		Name:       name,
		CampusID:   1,
		CategoryID: 1,
		Latitude:   31.5,
		Longitude:  118.5,
		Category:   campusmapDB.Category{ID: 1, Name: "教学楼", Icon: "book", Color: "#1890ff"},
	}
}

// ---------- 测试 ----------

func TestValidCoordinate(t *testing.T) {
	require.True(t, validCoordinate(campusmapDB.GeoPoint{Latitude: 31.5, Longitude: 118.5}))
	require.False(t, validCoordinate(campusmapDB.GeoPoint{Latitude: 0, Longitude: 0}))
	require.False(t, validCoordinate(campusmapDB.GeoPoint{Latitude: 91, Longitude: 0}))
	require.False(t, validCoordinate(campusmapDB.GeoPoint{Latitude: 0, Longitude: 181}))
}

func TestBootstrap_CacheHit(t *testing.T) {
	ctx := context.Background()
	cache := &mockCacheRepo{
		getBootstrapFn: func(_ context.Context, dest any) error {
			if v, ok := dest.(*BootstrapVO); ok {
				*v = BootstrapVO{Categories: []CategoryVO{{ID: 1, Name: "教学楼"}}}
			}
			return nil
		},
	}
	db := &mockDBRepo{}
	svc := NewService(db, cache)
	vo, err := svc.Bootstrap(ctx)
	require.NoError(t, err)
	require.Len(t, vo.Categories, 1)
	assert.Equal(t, "教学楼", vo.Categories[0].Name)
}

func TestBootstrap_CacheMiss(t *testing.T) {
	ctx := context.Background()
	cache := &mockCacheRepo{
		getBootstrapFn: func(_ context.Context, _ any) error {
			return errors.New("cache miss")
		},
		setBootstrapFn: func(_ context.Context, _ any, _ time.Duration) error {
			return nil
		},
	}
	db := &mockDBRepo{
		listCategoriesFn: func(_ context.Context, publishedOnly bool) ([]campusmapDB.Category, error) {
			return []campusmapDB.Category{{ID: 1, Name: "教学楼", SortOrder: 1}}, nil
		},
	}
	svc := NewService(db, cache)
	vo, err := svc.Bootstrap(ctx)
	require.NoError(t, err)
	require.Len(t, vo.Categories, 1)
	assert.Equal(t, "教学楼", vo.Categories[0].Name)
}

func TestGetPlaceByID_CacheHit(t *testing.T) {
	ctx := context.Background()
	cache := &mockCacheRepo{
		getPlaceFn: func(_ context.Context, id int, dest any) error {
			if v, ok := dest.(*campusmapDB.Place); ok {
				*v = testPlace(id, "图书馆")
			}
			return nil
		},
	}
	db := &mockDBRepo{}
	svc := NewService(db, cache)
	p, err := svc.GetPlaceByID(ctx, 1, true)
	require.NoError(t, err)
	assert.Equal(t, "图书馆", p.Name)
}

func TestGetPlaceByID_CacheMiss(t *testing.T) {
	ctx := context.Background()
	cache := &mockCacheRepo{
		getPlaceFn: func(_ context.Context, _ int, _ any) error {
			return errors.New("cache miss")
		},
		setPlaceFn: func(_ context.Context, _ int, _ any, _ time.Duration) error {
			return nil
		},
	}
	p := testPlace(1, "图书馆")
	db := &mockDBRepo{
		getPlaceFn: func(_ context.Context, id int, _ bool) (*campusmapDB.Place, error) {
			return &p, nil
		},
	}
	svc := NewService(db, cache)
	result, err := svc.GetPlaceByID(ctx, 1, true)
	require.NoError(t, err)
	assert.Equal(t, "图书馆", result.Name)
}

func TestGetPlaceByID_AdminNoCache(t *testing.T) {
	// 管理端查询不应使用缓存
	ctx := context.Background()
	cacheCalled := false
	cache := &mockCacheRepo{
		getPlaceFn: func(_ context.Context, _ int, _ any) error {
			cacheCalled = true
			return nil
		},
	}
	p := testPlace(1, "图书馆")
	db := &mockDBRepo{
		getPlaceFn: func(_ context.Context, id int, _ bool) (*campusmapDB.Place, error) {
			return &p, nil
		},
	}
	svc := NewService(db, cache)
	result, err := svc.GetPlaceByID(ctx, 1, false)
	require.NoError(t, err)
	assert.Equal(t, "图书馆", result.Name)
	assert.False(t, cacheCalled, "管理端不应查询缓存")
}

func TestTrending_CacheHit(t *testing.T) {
	ctx := context.Background()
	cache := &mockCacheRepo{
		getTrendingFn: func(_ context.Context, _ int, dest any) error {
			if v, ok := dest.(*[]PlaceSummaryVO); ok {
				*v = []PlaceSummaryVO{{ID: 1, Name: "图书馆"}}
			}
			return nil
		},
	}
	db := &mockDBRepo{}
	svc := NewService(db, cache)
	rows, err := svc.Trending(ctx, 1, 5)
	require.NoError(t, err)
	require.Len(t, rows, 1)
}

func TestTrending_CacheMiss(t *testing.T) {
	ctx := context.Background()
	cache := &mockCacheRepo{
		getTrendingFn: func(_ context.Context, _ int, _ any) error {
			return errors.New("cache miss")
		},
		setTrendingFn: func(_ context.Context, _ int, _ any, _ time.Duration) error {
			return nil
		},
	}
	db := &mockDBRepo{
		trendingFn: func(_ context.Context, campusID, limit int) ([]campusmapDB.Place, error) {
			return []campusmapDB.Place{testPlace(1, "图书馆")}, nil
		},
	}
	svc := NewService(db, cache)
	rows, err := svc.Trending(ctx, 1, 5)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "图书馆", rows[0].Name)
}

func TestSaveCategory_InvalidatesBootstrapCache(t *testing.T) {
	ctx := context.Background()
	var invalidated bool
	cache := &mockCacheRepo{
		invalidateByPrefixFn: func(_ context.Context, prefix string) error {
			if prefix == campusmapCache.CacheKeyBootstrap {
				invalidated = true
			}
			return nil
		},
	}
	db := &mockDBRepo{
		saveCategoryFn: func(_ context.Context, row *campusmapDB.Category) error {
			row.ID = 1 // 模拟数据库分配 ID
			return nil
		},
	}
	svc := NewService(db, cache)
	vo, err := svc.SaveCategory(ctx, &SaveCategoryRequest{Name: "食堂", Icon: "food", Color: "#ff0000"})
	require.NoError(t, err)
	assert.Equal(t, "食堂", vo.Name)
	assert.True(t, invalidated, "保存分类后应失效 Bootstrap 缓存")
}

func TestListPlaces_WithFilter(t *testing.T) {
	// 验证公共接口自动设置 status=published
	ctx := context.Background()
	cache := &mockCacheRepo{
		getPlacesFn: func(_ context.Context, _ string, _ any) error {
			return errors.New("cache miss")
		},
		setPlacesFn: func(_ context.Context, _ string, _ any, _ time.Duration) error {
			return nil
		},
	}
	db := &mockDBRepo{
		listPlacesFn: func(_ context.Context, f campusmapDB.PlaceFilter) (int64, []campusmapDB.Place, error) {
			assert.Equal(t, campusmapDB.StatusPublished, f.Status, "公共接口应自动设置 status=published")
			return 2, []campusmapDB.Place{testPlace(1, "图书馆"), testPlace(2, "食堂")}, nil
		},
	}
	svc := NewService(db, cache)
	vo, err := svc.ListPlaces(ctx, PlaceFilter{CampusID: 1, Page: 1, Size: 20}, true)
	require.NoError(t, err)
	assert.Equal(t, int64(2), vo.Total)
	require.Len(t, vo.Rows, 2)
}

func TestIncrementViews(t *testing.T) {
	ctx := context.Background()
	var called bool
	db := &mockDBRepo{
		incrementViewsFn: func(_ context.Context, id int) error {
			called = true
			assert.Equal(t, 1, id)
			return nil
		},
	}
	svc := NewService(db, &mockCacheRepo{})
	err := svc.IncrementViews(ctx, 1)
	require.NoError(t, err)
	assert.True(t, called)
}

func TestDeletePlace_InvalidatesPlaceCaches(t *testing.T) {
	ctx := context.Background()
	var invalidated []string
	cache := &mockCacheRepo{
		invalidateByPrefixFn: func(_ context.Context, prefix string) error {
			invalidated = append(invalidated, prefix)
			return nil
		},
	}
	db := &mockDBRepo{
		deletePlaceFn: func(_ context.Context, id int) error {
			return nil
		},
	}
	svc := NewService(db, cache)
	err := svc.DeletePlace(ctx, 1)
	require.NoError(t, err)
	require.Len(t, invalidated, 3, "应失效 places/place/trending 三个前缀")
	assert.Contains(t, invalidated, campusmapCache.CacheKeyPlaces)
	assert.Contains(t, invalidated, campusmapCache.CacheKeyPlace)
	assert.Contains(t, invalidated, campusmapCache.CacheKeyTrending)
}
