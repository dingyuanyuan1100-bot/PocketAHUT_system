package application

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/canteen/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/strutil"
	canteenDB "github.com/domye/campus/storage/database/canteen"
	canteenCache "github.com/domye/campus/storage/redis/canteen"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// ---------- 食堂 DB 仓库 stub ----------

// stubCanteenDB 可配置的食堂 DB 仓库替身，字段按方法分组。
type stubCanteenDB struct {
	window        *canteenDB.Window
	windowErr     error
	listWindows   []canteenDB.Window
	listWindowsN  int64
	listWindowsErr error

	createWindowErr error
	updateWindowErr error
	deleteWindowErr error

	categories       []canteenDB.DishCategory
	categoriesErr    error
	createCategoryErr error
	updateCategoryErr error
	deleteCategoryErr error

	listDishes      []canteenDB.DishRow
	listDishesN     int64
	listDishesErr   error
	createDishErr   error
	batchCreateErr  error
	updateDishErr   error
	deleteDishErr   error

	compareRows []canteenDB.CompareDishRow
	compareErr  error

	createdCategory *canteenDB.DishCategory
	createdWindow   *canteenDB.Window
	createdDish     *canteenDB.Dish
	createdDishes   []canteenDB.Dish
}

func (s *stubCanteenDB) ListWindows(_ context.Context, _, _ int, _ string, _, _ int) (int64, []canteenDB.Window, error) {
	return s.listWindowsN, s.listWindows, s.listWindowsErr
}
func (s *stubCanteenDB) GetWindowByID(_ context.Context, _ int) (*canteenDB.Window, error) {
	return s.window, s.windowErr
}
func (s *stubCanteenDB) CreateWindow(_ context.Context, w *canteenDB.Window) error {
	s.createdWindow = w
	return s.createWindowErr
}
func (s *stubCanteenDB) UpdateWindow(context.Context, int, map[string]any) error { return s.updateWindowErr }
func (s *stubCanteenDB) DeleteWindow(context.Context, int) error                 { return s.deleteWindowErr }

func (s *stubCanteenDB) ListCategories(_ context.Context) ([]canteenDB.DishCategory, error) {
	return s.categories, s.categoriesErr
}
func (s *stubCanteenDB) CreateCategory(_ context.Context, c *canteenDB.DishCategory) error {
	s.createdCategory = c
	return s.createCategoryErr
}
func (s *stubCanteenDB) UpdateCategory(context.Context, int, map[string]any) error { return s.updateCategoryErr }
func (s *stubCanteenDB) DeleteCategory(context.Context, int) error                 { return s.deleteCategoryErr }

func (s *stubCanteenDB) ListDishes(_ context.Context, _ canteenDB.DishFilter) (int64, []canteenDB.DishRow, error) {
	return s.listDishesN, s.listDishes, s.listDishesErr
}
func (s *stubCanteenDB) CreateDish(_ context.Context, d *canteenDB.Dish) error {
	s.createdDish = d
	return s.createDishErr
}
func (s *stubCanteenDB) BatchCreateDishes(_ context.Context, ds []canteenDB.Dish) error {
	s.createdDishes = ds
	return s.batchCreateErr
}
func (s *stubCanteenDB) UpdateDish(context.Context, int, map[string]any) error { return s.updateDishErr }
func (s *stubCanteenDB) DeleteDish(context.Context, int) error                 { return s.deleteDishErr }

func (s *stubCanteenDB) CompareDishes(_ context.Context, _, _, _ int, _ string, _, _ int, _ string) ([]canteenDB.CompareDishRow, error) {
	return s.compareRows, s.compareErr
}

var _ canteenDB.RepoInterface = (*stubCanteenDB)(nil)

// ---------- 食堂缓存仓库 stub ----------

// stubCanteenCache 可编程缓存替身；getErr 非 nil 表示 miss，命中时回填预置数据。
type stubCanteenCache struct {
	getErr         error
	setErr         error
	invalidateErr  error
	categories     []canteenDB.DishCategory
	windows        *httputil.PaginatedRows
	dishes         *httputil.PaginatedRows
	compare        *domain.CompareResponse
	invalidatePrefixes []string
	setCalls       atomic.Int64
}

func (c *stubCanteenCache) WindowsKey(any) string { return "test-hash" }
func (c *stubCanteenCache) DishesKey(any) string  { return "test-hash" }
func (c *stubCanteenCache) CompareKey(any) string { return "test-hash" }

func (c *stubCanteenCache) GetCategories(_ context.Context, dest any) error {
	if c.getErr != nil {
		return c.getErr
	}
	if d, ok := dest.(*[]canteenDB.DishCategory); ok {
		*d = c.categories
	}
	return nil
}
func (c *stubCanteenCache) SetCategories(context.Context, any, time.Duration) error {
	c.setCalls.Add(1)
	return c.setErr
}

func (c *stubCanteenCache) GetWindows(_ context.Context, _ string, dest any) error {
	if c.getErr != nil {
		return c.getErr
	}
	if d, ok := dest.(*httputil.PaginatedRows); ok && c.windows != nil {
		*d = *c.windows
	}
	return nil
}
func (c *stubCanteenCache) SetWindows(context.Context, string, any, time.Duration) error {
	c.setCalls.Add(1)
	return c.setErr
}

func (c *stubCanteenCache) GetDishes(_ context.Context, _ string, dest any) error {
	if c.getErr != nil {
		return c.getErr
	}
	if d, ok := dest.(*httputil.PaginatedRows); ok && c.dishes != nil {
		*d = *c.dishes
	}
	return nil
}
func (c *stubCanteenCache) SetDishes(context.Context, string, any, time.Duration) error {
	c.setCalls.Add(1)
	return c.setErr
}

func (c *stubCanteenCache) GetCompare(_ context.Context, _ string, dest any) error {
	if c.getErr != nil {
		return c.getErr
	}
	if d, ok := dest.(*domain.CompareResponse); ok && c.compare != nil {
		*d = *c.compare
	}
	return nil
}
func (c *stubCanteenCache) SetCompare(context.Context, string, any, time.Duration) error {
	c.setCalls.Add(1)
	return c.setErr
}

func (c *stubCanteenCache) InvalidateByPrefix(_ context.Context, prefix string) error {
	c.invalidatePrefixes = append(c.invalidatePrefixes, prefix)
	return c.invalidateErr
}

var _ canteenCache.CacheRepoInterface = (*stubCanteenCache)(nil)

// newCanteenService 构造食堂 Service（TTL 配置由调用方传入）。
func newCanteenService(db *stubCanteenDB, cache *stubCanteenCache) *Service {
	return NewService(db, cache, CacheTTLConfig{Windows: 300, Categories: 300, Dishes: 120, Compare: 120})
}

func TestListCategories_CacheHit(t *testing.T) {
	db := &stubCanteenDB{}
	cache := &stubCanteenCache{categories: []canteenDB.DishCategory{{ID: 1, Name: "热菜"}}}
	svc := newCanteenService(db, cache)

	got, err := svc.ListCategories(context.Background())
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, "热菜", got[0].Name)
}

func TestListCategories_CacheMissSuccess(t *testing.T) {
	db := &stubCanteenDB{categories: []canteenDB.DishCategory{{ID: 2, Name: "凉菜"}}}
	cache := &stubCanteenCache{getErr: errors.New("miss")}
	svc := newCanteenService(db, cache)

	got, err := svc.ListCategories(context.Background())
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, int64(1), cache.setCalls.Load())
}

func TestListCategories_DBError(t *testing.T) {
	db := &stubCanteenDB{categoriesErr: errors.New("db down")}
	cache := &stubCanteenCache{getErr: errors.New("miss")}
	svc := newCanteenService(db, cache)

	_, err := svc.ListCategories(context.Background())
	require.EqualError(t, err, "db down")
}

func TestCreateCategory_Success(t *testing.T) {
	db := &stubCanteenDB{}
	cache := &stubCanteenCache{}
	svc := newCanteenService(db, cache)

	got, err := svc.CreateCategory(context.Background(), &CreateCategoryRequest{Name: "主食", SortOrder: 3})
	require.NoError(t, err)
	require.Equal(t, "主食", got.Name)
	require.Equal(t, "主食", db.createdCategory.Name)
	require.Equal(t, []string{canteenCache.CacheKeyCategories}, cache.invalidatePrefixes)
}

func TestCreateCategory_DBError(t *testing.T) {
	db := &stubCanteenDB{createCategoryErr: errors.New("dup")}
	svc := newCanteenService(db, &stubCanteenCache{})

	_, err := svc.CreateCategory(context.Background(), &CreateCategoryRequest{Name: "主食"})
	require.EqualError(t, err, "dup")
}

func TestUpdateCategory_Success(t *testing.T) {
	db := &stubCanteenDB{}
	cache := &stubCanteenCache{}
	svc := newCanteenService(db, cache)

	require.NoError(t, svc.UpdateCategory(context.Background(), 1, map[string]any{"name": "新名"}))
	require.Equal(t, []string{canteenCache.CacheKeyCategories}, cache.invalidatePrefixes)
}

func TestUpdateCategory_DBError(t *testing.T) {
	db := &stubCanteenDB{updateCategoryErr: errors.New("db down")}
	svc := newCanteenService(db, &stubCanteenCache{})

	require.EqualError(t, svc.UpdateCategory(context.Background(), 1, nil), "db down")
}

func TestDeleteCategory_Success(t *testing.T) {
	db := &stubCanteenDB{}
	cache := &stubCanteenCache{}
	svc := newCanteenService(db, cache)

	require.NoError(t, svc.DeleteCategory(context.Background(), 1))
	require.Equal(t, []string{canteenCache.CacheKeyCategories}, cache.invalidatePrefixes)
}

func TestDeleteCategory_DBError(t *testing.T) {
	db := &stubCanteenDB{deleteCategoryErr: errors.New("fk")}
	svc := newCanteenService(db, &stubCanteenCache{})

	require.EqualError(t, svc.DeleteCategory(context.Background(), 1), "fk")
}

func TestListWindows_CacheHit(t *testing.T) {
	db := &stubCanteenDB{}
	cache := &stubCanteenCache{windows: &httputil.PaginatedRows{Total: 1, Rows: []canteenDB.Window{{ID: 9, Name: "麻辣香锅"}}}}
	svc := newCanteenService(db, cache)

	got, err := svc.ListWindows(context.Background(), &WindowQuery{Page: 1, Size: 10})
	require.NoError(t, err)
	require.Equal(t, int64(1), got.Total)
}

func TestListWindows_CacheMissSuccess(t *testing.T) {
	db := &stubCanteenDB{listWindowsN: 1, listWindows: []canteenDB.Window{{ID: 1, Name: "窗口A"}}}
	cache := &stubCanteenCache{getErr: errors.New("miss")}
	svc := newCanteenService(db, cache)

	got, err := svc.ListWindows(context.Background(), &WindowQuery{Page: 1, Size: 10})
	require.NoError(t, err)
	require.Equal(t, int64(1), got.Total)
	require.Equal(t, int64(1), cache.setCalls.Load())
}

func TestListWindows_DBError(t *testing.T) {
	db := &stubCanteenDB{listWindowsErr: errors.New("db down")}
	svc := newCanteenService(db, &stubCanteenCache{getErr: errors.New("miss")})

	_, err := svc.ListWindows(context.Background(), &WindowQuery{})
	require.EqualError(t, err, "db down")
}

func TestCreateWindow_Success(t *testing.T) {
	db := &stubCanteenDB{}
	cache := &stubCanteenCache{}
	svc := newCanteenService(db, cache)

	got, err := svc.CreateWindow(context.Background(), &CreateWindowRequest{CanteenID: 1, CampusID: 1, Name: "窗口B", Desc: "备注", Status: 1})
	require.NoError(t, err)
	require.Equal(t, "窗口B", got.Name)
	require.NotNil(t, db.createdWindow.Desc)
	require.Equal(t, "备注", *db.createdWindow.Desc)
	require.Equal(t, []string{canteenCache.CacheKeyWindows}, cache.invalidatePrefixes)
}

func TestCreateWindow_DBError(t *testing.T) {
	db := &stubCanteenDB{createWindowErr: errors.New("db down")}
	svc := newCanteenService(db, &stubCanteenCache{})

	_, err := svc.CreateWindow(context.Background(), &CreateWindowRequest{CanteenID: 1, Name: "w"})
	require.EqualError(t, err, "db down")
}

func TestUpdateWindow_DBError(t *testing.T) {
	db := &stubCanteenDB{updateWindowErr: errors.New("db down")}
	svc := newCanteenService(db, &stubCanteenCache{})

	require.EqualError(t, svc.UpdateWindow(context.Background(), 1, nil), "db down")
}

func TestDeleteWindow_DBError(t *testing.T) {
	db := &stubCanteenDB{deleteWindowErr: errors.New("db down")}
	svc := newCanteenService(db, &stubCanteenCache{})

	require.EqualError(t, svc.DeleteWindow(context.Background(), 1), "db down")
}

func TestListDishes_CacheHit(t *testing.T) {
	db := &stubCanteenDB{}
	cache := &stubCanteenCache{dishes: &httputil.PaginatedRows{Total: 2, Rows: []any{"x"}}}
	svc := newCanteenService(db, cache)

	got, err := svc.ListDishes(context.Background(), &DishQuery{})
	require.NoError(t, err)
	require.Equal(t, int64(2), got.Total)
}

func TestListDishes_CacheMissSuccess(t *testing.T) {
	tags := "辣"
	db := &stubCanteenDB{
		listDishesN: 1,
		listDishes: []canteenDB.DishRow{{
			Dish: canteenDB.Dish{ID: 3, WindowID: 1, Name: "麻婆豆腐", Price: 8, OriginPrice: 10, Status: 1, Tags: &tags},
			WindowName: "窗口A", CategoryName: "热菜", CanteenID: 1,
		}},
	}
	cache := &stubCanteenCache{getErr: errors.New("miss")}
	svc := newCanteenService(db, cache)

	got, err := svc.ListDishes(context.Background(), &DishQuery{})
	require.NoError(t, err)
	require.Equal(t, int64(1), got.Total)
	rows, ok := got.Rows.([]domain.DishVO)
	require.True(t, ok)
	require.Len(t, rows, 1)
	require.Equal(t, "麻婆豆腐", rows[0].Name)
	require.Equal(t, "一食堂", rows[0].CanteenName)
	require.Equal(t, "辣", rows[0].Tags)
	require.Equal(t, int64(1), cache.setCalls.Load())
}

func TestListDishes_DBError(t *testing.T) {
	db := &stubCanteenDB{listDishesErr: errors.New("db down")}
	svc := newCanteenService(db, &stubCanteenCache{getErr: errors.New("miss")})

	_, err := svc.ListDishes(context.Background(), &DishQuery{})
	require.EqualError(t, err, "db down")
}

func TestCreateDish_WindowNotFound(t *testing.T) {
	db := &stubCanteenDB{windowErr: gorm.ErrRecordNotFound}
	svc := newCanteenService(db, &stubCanteenCache{})

	_, err := svc.CreateDish(context.Background(), &CreateDishRequest{WindowID: 99, Name: "x", Price: 1})
	var appErr *apperror.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, apperror.ErrCodeNotFound, appErr.Code)
}

func TestCreateDish_WindowCheckError(t *testing.T) {
	db := &stubCanteenDB{windowErr: errors.New("db down")}
	svc := newCanteenService(db, &stubCanteenCache{})

	_, err := svc.CreateDish(context.Background(), &CreateDishRequest{WindowID: 1})
	require.EqualError(t, err, "db down")
}

func TestCreateDish_Success(t *testing.T) {
	db := &stubCanteenDB{window: &canteenDB.Window{ID: 1}}
	cache := &stubCanteenCache{}
	svc := newCanteenService(db, cache)

	got, err := svc.CreateDish(context.Background(), &CreateDishRequest{WindowID: 1, Name: "盖饭", Price: 12, OriginPrice: 15, Tags: "招牌"})
	require.NoError(t, err)
	require.Equal(t, "盖饭", got.Name)
	require.Equal(t, "招牌", *db.createdDish.Tags)
	require.Equal(t, []string{canteenCache.CacheKeyDishes, canteenCache.CacheKeyCompare}, cache.invalidatePrefixes)
}

func TestBatchCreateDishes_WindowNotFound(t *testing.T) {
	db := &stubCanteenDB{windowErr: gorm.ErrRecordNotFound}
	svc := newCanteenService(db, &stubCanteenCache{})

	_, err := svc.BatchCreateDishes(context.Background(), &BatchCreateDishRequest{WindowID: 99, Dishes: []BatchDishItem{{Name: "a", Price: 1}}})
	var appErr *apperror.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, apperror.ErrCodeNotFound, appErr.Code)
}

func TestBatchCreateDishes_Success(t *testing.T) {
	db := &stubCanteenDB{window: &canteenDB.Window{ID: 1}}
	cache := &stubCanteenCache{}
	svc := newCanteenService(db, cache)

	n, err := svc.BatchCreateDishes(context.Background(), &BatchCreateDishRequest{WindowID: 1, Dishes: []BatchDishItem{{Name: "a", Price: 1}, {Name: "b", Price: 2}}})
	require.NoError(t, err)
	require.Equal(t, 2, n)
	require.Len(t, db.createdDishes, 2)
	require.Equal(t, 1, db.createdDishes[0].Status, "批量导入默认上架")
}

func TestUpdateDish_DBError(t *testing.T) {
	db := &stubCanteenDB{updateDishErr: errors.New("db down")}
	svc := newCanteenService(db, &stubCanteenCache{})

	require.EqualError(t, svc.UpdateDish(context.Background(), 1, nil), "db down")
}

func TestDeleteDish_DBError(t *testing.T) {
	db := &stubCanteenDB{deleteDishErr: errors.New("db down")}
	svc := newCanteenService(db, &stubCanteenCache{})

	require.EqualError(t, svc.DeleteDish(context.Background(), 1), "db down")
}

func TestCompare_CacheHit(t *testing.T) {
	db := &stubCanteenDB{}
	cache := &stubCanteenCache{compare: &domain.CompareResponse{Total: 3}}
	svc := newCanteenService(db, cache)

	got, err := svc.Compare(context.Background(), &CompareQuery{})
	require.NoError(t, err)
	require.Equal(t, int64(3), got.Total)
}

func TestCompare_MissSuccess(t *testing.T) {
	db := &stubCanteenDB{compareRows: []canteenDB.CompareDishRow{
		{DishRow: canteenDB.DishRow{Dish: canteenDB.Dish{ID: 1, Name: "A", Price: 5}}, TotalCount: 2, MinPrice: 3, MaxPrice: 9},
		{DishRow: canteenDB.DishRow{Dish: canteenDB.Dish{ID: 2, Name: "B", Price: 3}}, TotalCount: 2, MinPrice: 3, MaxPrice: 9},
	}}
	cache := &stubCanteenCache{getErr: errors.New("miss")}
	svc := newCanteenService(db, cache)

	got, err := svc.Compare(context.Background(), &CompareQuery{Sort: "asc"})
	require.NoError(t, err)
	require.Equal(t, int64(2), got.Total)
	require.Equal(t, 2, got.Stats.Count)
	require.Equal(t, 3.0, got.Stats.MinPrice)
	require.Equal(t, 9.0, got.Stats.MaxPrice)
	require.False(t, got.Items[0].IsLowest, "价格非最低不应标记")
	require.True(t, got.Items[1].IsLowest, "价格等于最低价应标记")
}

func TestCompare_DescSort(t *testing.T) {
	db := &stubCanteenDB{compareRows: []canteenDB.CompareDishRow{{DishRow: canteenDB.DishRow{Dish: canteenDB.Dish{Name: "A"}}}}}
	cache := &stubCanteenCache{getErr: errors.New("miss")}
	svc := newCanteenService(db, cache)

	got, err := svc.Compare(context.Background(), &CompareQuery{Sort: "desc"})
	require.NoError(t, err)
	require.Len(t, got.Items, 1)
	require.Equal(t, int64(1), cache.setCalls.Load())
}

func TestCompare_EmptyRows(t *testing.T) {
	db := &stubCanteenDB{compareRows: []canteenDB.CompareDishRow{}}
	cache := &stubCanteenCache{getErr: errors.New("miss")}
	svc := newCanteenService(db, cache)

	got, err := svc.Compare(context.Background(), &CompareQuery{})
	require.NoError(t, err)
	require.Equal(t, int64(0), got.Total)
	require.Empty(t, got.Items)
	require.Equal(t, 0, got.Stats.Count)
}

func TestCompare_DBError(t *testing.T) {
	db := &stubCanteenDB{compareErr: errors.New("db down")}
	svc := newCanteenService(db, &stubCanteenCache{getErr: errors.New("miss")})

	_, err := svc.Compare(context.Background(), &CompareQuery{})
	require.EqualError(t, err, "db down")
}

// TestInvalidateCache_ErrorLogged 缓存失效失败仅记录日志，不阻断主流程。
func TestInvalidateCache_ErrorLogged(t *testing.T) {
	db := &stubCanteenDB{}
	cache := &stubCanteenCache{invalidateErr: errors.New("redis down")}
	svc := newCanteenService(db, cache)

	err := svc.DeleteWindow(context.Background(), 1)
	require.NoError(t, err, "缓存失效失败不应向上返回错误")
}

func TestTTLConfigFromApp(t *testing.T) {
	got := TTLConfigFromApp(config.CanteenConfig{CacheTTLWindows: 100, CacheTTLCategories: 200, CacheTTLDishes: 300, CacheTTLCompare: 400})
	require.Equal(t, CacheTTLConfig{Windows: 100, Categories: 200, Dishes: 300, Compare: 400}, got)
}

func TestToDishVO(t *testing.T) {
	got := toDishVO(canteenDB.DishRow{
		Dish: canteenDB.Dish{ID: 1, WindowID: 2, Name: "x", Tags: strutil.StringPtr("辣")},
		CanteenID: 2,
	}, true)
	require.Equal(t, "二食堂", got.CanteenName)
	require.True(t, got.IsLowest)
}
