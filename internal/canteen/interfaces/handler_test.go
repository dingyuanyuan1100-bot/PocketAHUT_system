package interfaces

import (
	"github.com/domye/campus/pkg/dbutil"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/canteen/application"
	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
	canteenDB "github.com/domye/campus/storage/database/canteen"
	commentDB "github.com/domye/campus/storage/database/comment"
	userDB "github.com/domye/campus/storage/database/user"
	canteenCache "github.com/domye/campus/storage/redis/canteen"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stubExtUserRepo 最小 DB 仓库替身。
type stubExtUserRepo struct{}
func (r *stubExtUserRepo) GetSysUserByUserID(_ context.Context, _, _ string) (*credential.BindingInfo, error) { return nil, nil }
func (r *stubExtUserRepo) GetSysUserByUsername(_ context.Context, _, _ string) (*credential.BindingInfo, error) { return nil, nil }
func (r *stubExtUserRepo) ListSysUsersByUserID(_ context.Context, _ string) ([]credential.BindingInfo, error) { return nil, nil }
func (r *stubExtUserRepo) UpsertSysUser(_ context.Context, _, _, _, _ string) error { return nil }
func (r *stubExtUserRepo) DeleteSysUser(_ context.Context, _, _ string) error { return nil }
func (r *stubExtUserRepo) UpdateVpnEnabled(_ context.Context, _, _ string, _ *bool) error { return nil }

// TestMain 初始化测试配置：路由注册时 AdminAuth/Auth/APIRateLimit 会读取 config。
func TestMain(m *testing.M) {
	config.SetForTesting(config.Config{
		App:         config.AppConfig{ConfigVersion: "test", GinMode: gin.TestMode, LogDir: "./logs"},
		Auth:        config.AuthConfig{JWTSecret: "test-secret", AdminSecret: "test-admin"},
		Database:    config.DatabaseConfig{DSN: "test-dsn", SysPasswordEncryptKey: "test-key"},
		Dorm:        config.DormConfig{TaskID: "t"},
	})
	os.Exit(m.Run())
}

// ---------- 测试替身 ----------

// stubDBRepo 可编程的食堂 DB 仓储替身：未配置的方法返回零值，走缓存穿透路径。
type stubDBRepo struct {
	listWindowsFn    func(ctx context.Context, campusID, canteenID int, keyword string, page, size int) (int64, []canteenDB.Window, error)
	getWindowByIDFn  func(ctx context.Context, id int) (*canteenDB.Window, error)
	createWindowFn   func(ctx context.Context, w *canteenDB.Window) error
	updateWindowFn   func(ctx context.Context, id int, data map[string]any) error
	deleteWindowFn   func(ctx context.Context, id int) error
	listCategoriesFn func(ctx context.Context) ([]canteenDB.DishCategory, error)
	createCategoryFn func(ctx context.Context, c *canteenDB.DishCategory) error
	updateCategoryFn func(ctx context.Context, id int, data map[string]any) error
	deleteCategoryFn func(ctx context.Context, id int) error
	listDishesFn     func(ctx context.Context, f canteenDB.DishFilter) (int64, []canteenDB.DishRow, error)
	createDishFn     func(ctx context.Context, d *canteenDB.Dish) error
	batchDishesFn    func(ctx context.Context, dishes []canteenDB.Dish) error
	updateDishFn     func(ctx context.Context, id int, data map[string]any) error
	deleteDishFn     func(ctx context.Context, id int) error
	compareDishesFn  func(ctx context.Context, campusID, canteenID, categoryID int, keyword string, page, size int, order string) ([]canteenDB.CompareDishRow, error)
}

func (s *stubDBRepo) ListWindows(ctx context.Context, campusID, canteenID int, keyword string, page, size int) (int64, []canteenDB.Window, error) {
	if s.listWindowsFn != nil {
		return s.listWindowsFn(ctx, campusID, canteenID, keyword, page, size)
	}
	return 0, nil, nil
}
func (s *stubDBRepo) GetWindowByID(ctx context.Context, id int) (*canteenDB.Window, error) {
	if s.getWindowByIDFn != nil {
		return s.getWindowByIDFn(ctx, id)
	}
	return nil, nil
}
func (s *stubDBRepo) CreateWindow(ctx context.Context, w *canteenDB.Window) error {
	if s.createWindowFn != nil {
		return s.createWindowFn(ctx, w)
	}
	return nil
}
func (s *stubDBRepo) UpdateWindow(ctx context.Context, id int, data map[string]any) error {
	if s.updateWindowFn != nil {
		return s.updateWindowFn(ctx, id, data)
	}
	return nil
}
func (s *stubDBRepo) DeleteWindow(ctx context.Context, id int) error {
	if s.deleteWindowFn != nil {
		return s.deleteWindowFn(ctx, id)
	}
	return nil
}
func (s *stubDBRepo) ListCategories(ctx context.Context) ([]canteenDB.DishCategory, error) {
	if s.listCategoriesFn != nil {
		return s.listCategoriesFn(ctx)
	}
	return nil, nil
}
func (s *stubDBRepo) CreateCategory(ctx context.Context, c *canteenDB.DishCategory) error {
	if s.createCategoryFn != nil {
		return s.createCategoryFn(ctx, c)
	}
	return nil
}
func (s *stubDBRepo) UpdateCategory(ctx context.Context, id int, data map[string]any) error {
	if s.updateCategoryFn != nil {
		return s.updateCategoryFn(ctx, id, data)
	}
	return nil
}
func (s *stubDBRepo) DeleteCategory(ctx context.Context, id int) error {
	if s.deleteCategoryFn != nil {
		return s.deleteCategoryFn(ctx, id)
	}
	return nil
}
func (s *stubDBRepo) ListDishes(ctx context.Context, f canteenDB.DishFilter) (int64, []canteenDB.DishRow, error) {
	if s.listDishesFn != nil {
		return s.listDishesFn(ctx, f)
	}
	return 0, nil, nil
}
func (s *stubDBRepo) CreateDish(ctx context.Context, d *canteenDB.Dish) error {
	if s.createDishFn != nil {
		return s.createDishFn(ctx, d)
	}
	return nil
}
func (s *stubDBRepo) BatchCreateDishes(ctx context.Context, dishes []canteenDB.Dish) error {
	if s.batchDishesFn != nil {
		return s.batchDishesFn(ctx, dishes)
	}
	return nil
}
func (s *stubDBRepo) UpdateDish(ctx context.Context, id int, data map[string]any) error {
	if s.updateDishFn != nil {
		return s.updateDishFn(ctx, id, data)
	}
	return nil
}
func (s *stubDBRepo) DeleteDish(ctx context.Context, id int) error {
	if s.deleteDishFn != nil {
		return s.deleteDishFn(ctx, id)
	}
	return nil
}
func (s *stubDBRepo) CompareDishes(ctx context.Context, campusID, canteenID, categoryID int, keyword string, page, size int, order string) ([]canteenDB.CompareDishRow, error) {
	if s.compareDishesFn != nil {
		return s.compareDishesFn(ctx, campusID, canteenID, categoryID, keyword, page, size, order)
	}
	return nil, nil
}

var _ canteenDB.RepoInterface = (*stubDBRepo)(nil)

// stubCacheRepo 缓存穿透替身：Get 恒返回错误（走 DB），Set 成功。
type stubCacheRepo struct{}

func (r *stubCacheRepo) ParamsHash(params any) string { return "" }
func (r *stubCacheRepo) SetDishes(ctx context.Context, paramsHash string, dishes any, ttl time.Duration) error {
	return nil
}
func (r *stubCacheRepo) GetDishes(ctx context.Context, paramsHash string, dest any) error {
	return errors.New("cache miss")
}
func (r *stubCacheRepo) SetWindows(ctx context.Context, paramsHash string, windows any, ttl time.Duration) error {
	return nil
}
func (r *stubCacheRepo) GetWindows(ctx context.Context, paramsHash string, dest any) error {
	return errors.New("cache miss")
}
func (r *stubCacheRepo) SetCompare(ctx context.Context, paramsHash string, data any, ttl time.Duration) error {
	return nil
}
func (r *stubCacheRepo) GetCompare(ctx context.Context, paramsHash string, dest any) error {
	return errors.New("cache miss")
}
func (r *stubCacheRepo) SetCategories(ctx context.Context, categories any, ttl time.Duration) error {
	return nil
}
func (r *stubCacheRepo) GetCategories(ctx context.Context, dest any) error {
	return errors.New("cache miss")
}
func (r *stubCacheRepo) InvalidateByPrefix(ctx context.Context, prefix string) error { return nil }

var _ canteenCache.CacheRepoInterface = (*stubCacheRepo)(nil)

// stubCommentRepo 可编程的评论仓储替身。
type stubCommentRepo struct {
	createFn       func(ctx context.Context, c *commentDB.Comment) error
	listByWindowFn func(ctx context.Context, windowID, page, size int) (int64, []commentDB.Comment, error)
	deleteFn       func(ctx context.Context, commentID, userID int) (int64, error)
	deleteByIDFn   func(ctx context.Context, commentID int) (int64, error)
	approveFn      func(ctx context.Context, commentID, status int) (int64, error)
	adminCountFn   func(ctx context.Context, statusFilter string) (int64, error)
	adminListFn    func(ctx context.Context, statusFilter string, page, size int) ([]commentDB.AdminCommentRow, error)
	randomFn       func(ctx context.Context, limit int) ([]commentDB.RandomCommentRow, error)
	getByIDFn      func(ctx context.Context, id int) (*commentDB.Comment, error)
}

func (s *stubCommentRepo) Create(ctx context.Context, c *commentDB.Comment) error {
	if s.createFn != nil {
		return s.createFn(ctx, c)
	}
	return nil
}
func (s *stubCommentRepo) ListByWindow(ctx context.Context, windowID, page, size int) (int64, []commentDB.Comment, error) {
	if s.listByWindowFn != nil {
		return s.listByWindowFn(ctx, windowID, page, size)
	}
	return 0, nil, nil
}
func (s *stubCommentRepo) Delete(ctx context.Context, commentID, userID int) (int64, error) {
	if s.deleteFn != nil {
		return s.deleteFn(ctx, commentID, userID)
	}
	return 0, nil
}
func (s *stubCommentRepo) DeleteByID(ctx context.Context, commentID int) (int64, error) {
	if s.deleteByIDFn != nil {
		return s.deleteByIDFn(ctx, commentID)
	}
	return 0, nil
}
func (s *stubCommentRepo) Approve(ctx context.Context, commentID, status int) (int64, error) {
	if s.approveFn != nil {
		return s.approveFn(ctx, commentID, status)
	}
	return 0, nil
}
func (s *stubCommentRepo) AdminCount(ctx context.Context, statusFilter string) (int64, error) {
	if s.adminCountFn != nil {
		return s.adminCountFn(ctx, statusFilter)
	}
	return 0, nil
}
func (s *stubCommentRepo) AdminList(ctx context.Context, statusFilter string, page, size int) ([]commentDB.AdminCommentRow, error) {
	if s.adminListFn != nil {
		return s.adminListFn(ctx, statusFilter, page, size)
	}
	return nil, nil
}
func (s *stubCommentRepo) Random(ctx context.Context, limit int) ([]commentDB.RandomCommentRow, error) {
	if s.randomFn != nil {
		return s.randomFn(ctx, limit)
	}
	return nil, nil
}
func (s *stubCommentRepo) GetByID(ctx context.Context, id int) (*commentDB.Comment, error) {
	if s.getByIDFn != nil {
		return s.getByIDFn(ctx, id)
	}
	return nil, nil
}

var _ commentDB.RepoInterface = (*stubCommentRepo)(nil)

// stubUserRepo 可编程的用户仓储替身（评论服务仅用 GetUsersByIDs）。
type stubUserRepo struct {
	getUsersByIDsFn func(ctx context.Context, ids []int) (map[int]*userDB.User, error)
}

func (s *stubUserRepo) CreateUser(ctx context.Context, user *userDB.User) error { return nil }
func (s *stubUserRepo) GetUserByUsername(ctx context.Context, username string) (*userDB.User, error) {
	return nil, nil
}
func (s *stubUserRepo) GetUserByID(ctx context.Context, id string) (*userDB.User, error) {
	return nil, nil
}
func (s *stubUserRepo) GetUsersByIDs(ctx context.Context, ids []int) (map[int]*userDB.User, error) {
	if s.getUsersByIDsFn != nil {
		return s.getUsersByIDsFn(ctx, ids)
	}
	return nil, nil
}
func (s *stubUserRepo) GetUserByEmail(ctx context.Context, email string) (*userDB.User, error) {
	return nil, nil
}
func (s *stubUserRepo) GetUserByWeChatID(ctx context.Context, wechatID string) (*userDB.User, error) {
	return nil, nil
}
func (s *stubUserRepo) UpdateLastLoginTime(ctx context.Context, userID int, lastLoginAt int64) error {
	return nil
}
func (s *stubUserRepo) UpdateUserWeChatID(ctx context.Context, userID int, wechatID *string) error {
	return nil
}
func (s *stubUserRepo) UpdateUserProfile(ctx context.Context, userID int, updates map[string]any) error {
	return nil
}
func (s *stubUserRepo) UpdateUserPassword(ctx context.Context, userID int, hashedPassword string) error {
	return nil
}
func (s *stubUserRepo) UpdateUserEmail(ctx context.Context, userID int, email *string) error {
	return nil
}

var _ userDB.UserRepoInterface = (*stubUserRepo)(nil)

// ---------- 测试辅助 ----------

// newGin 构造 gin 测试上下文与响应记录器，支持 JSON body 与路径参数。
func newGin(t *testing.T, method, target, body string, params gin.Params) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Params = params
	return c, w
}

// setUserID 模拟 Auth 中间件写入的用户 ID。
func setUserID(c *gin.Context, id string) {
	c.Set(middleware.ContextKeyUserID, id)
}

// decodeResp 解析统一响应结构。
func decodeResp(t *testing.T, w *httptest.ResponseRecorder) response.Response {
	t.Helper()
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	return resp
}

// newHandlers 构造被测 Handler 与 CommentHandler。
func newHandlers(dbRepo *stubDBRepo, commentRepo *stubCommentRepo, userRepo *stubUserRepo) (*Handler, *CommentHandler) {
	ttl := application.CacheTTLConfig{Windows: 300, Categories: 300, Dishes: 120, Compare: 120}
	svc := application.NewService(dbRepo, &stubCacheRepo{}, ttl)
	commentSvc := application.NewCommentService(commentRepo, &stubUserRepo{}, dbRepo)
	return NewHandler(svc), NewCommentHandler(commentSvc)
}

// assertError 断言错误响应：HTTP 状态码与业务错误码一致。
func assertError(t *testing.T, w *httptest.ResponseRecorder, httpStatus int, code apperror.ErrorCode) {
	t.Helper()
	require.Equal(t, httpStatus, w.Code, "HTTP 状态码不符: %s", w.Body.String())
	resp := decodeResp(t, w)
	assert.Equal(t, string(code), resp.ErrorCode)
}

// assertSuccess 断言成功响应：HTTP 200 + response.Success 结构。
func assertSuccess(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	require.Equal(t, http.StatusOK, w.Code, "HTTP 状态码不符: %s", w.Body.String())
	resp := decodeResp(t, w)
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "success", resp.Message)
}

// ---------- 窗口 ----------

func TestListWindowsSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := &stubDBRepo{listWindowsFn: func(ctx context.Context, campusID, canteenID int, keyword string, page, size int) (int64, []canteenDB.Window, error) {
		return 1, []canteenDB.Window{{ID: 1, Name: "窗口A"}}, nil
	}}
	h, _ := newHandlers(db, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodGet, "/admin/window", "", nil)
	h.ListWindows(c)
	assertSuccess(t, w)
}

func TestListWindowsDBError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := &stubDBRepo{listWindowsFn: func(ctx context.Context, campusID, canteenID int, keyword string, page, size int) (int64, []canteenDB.Window, error) {
		return 0, nil, errors.New("db down")
	}}
	h, _ := newHandlers(db, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodGet, "/admin/window", "", nil)
	h.ListWindows(c)
	assertError(t, w, http.StatusInternalServerError, apperror.ErrCodeDBError)
}

func TestCreateWindowSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _ := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodPost, "/admin/window", `{"canteen_id":1,"name":"窗口A"}`, nil)
	h.CreateWindow(c)
	assertSuccess(t, w)
}

func TestCreateWindowBindFail(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _ := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodPost, "/admin/window", `{}`, nil)
	h.CreateWindow(c)
	assertError(t, w, http.StatusBadRequest, apperror.ErrCodeInvalidParam)
}

func TestUpdateWindowInvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _ := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodPut, "/admin/window/0", `{"name":"x"}`, gin.Params{{Key: "id", Value: "0"}})
	h.UpdateWindow(c)
	assertError(t, w, http.StatusBadRequest, apperror.ErrCodeInvalidParam)
}

func TestUpdateWindowBindFail(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _ := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodPut, "/admin/window/1", `{invalid`, gin.Params{{Key: "id", Value: "1"}})
	h.UpdateWindow(c)
	assertError(t, w, http.StatusBadRequest, apperror.ErrCodeInvalidParam)
}

func TestUpdateWindowSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _ := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodPut, "/admin/window/1", `{"name":"x"}`, gin.Params{{Key: "id", Value: "1"}})
	h.UpdateWindow(c)
	assertSuccess(t, w)
}

func TestUpdateWindowDBError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := &stubDBRepo{updateWindowFn: func(ctx context.Context, id int, data map[string]any) error {
		return errors.New("db down")
	}}
	h, _ := newHandlers(db, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodPut, "/admin/window/1", `{"name":"x"}`, gin.Params{{Key: "id", Value: "1"}})
	h.UpdateWindow(c)
	assertError(t, w, http.StatusInternalServerError, apperror.ErrCodeDBError)
}

func TestDeleteWindowInvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _ := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodDelete, "/admin/window/0", "", gin.Params{{Key: "id", Value: "0"}})
	h.DeleteWindow(c)
	assertError(t, w, http.StatusBadRequest, apperror.ErrCodeInvalidParam)
}

func TestDeleteWindowSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _ := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodDelete, "/admin/window/1", "", gin.Params{{Key: "id", Value: "1"}})
	h.DeleteWindow(c)
	assertSuccess(t, w)
}

// ---------- 分类 ----------

func TestListCategoriesSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := &stubDBRepo{listCategoriesFn: func(ctx context.Context) ([]canteenDB.DishCategory, error) {
		return []canteenDB.DishCategory{{ID: 1, Name: "套餐"}}, nil
	}}
	h, _ := newHandlers(db, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodGet, "/admin/dish-category", "", nil)
	h.ListCategories(c)
	assertSuccess(t, w)
}

func TestListCategoriesDBError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := &stubDBRepo{listCategoriesFn: func(ctx context.Context) ([]canteenDB.DishCategory, error) {
		return nil, errors.New("db down")
	}}
	h, _ := newHandlers(db, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodGet, "/admin/dish-category", "", nil)
	h.ListCategories(c)
	assertError(t, w, http.StatusInternalServerError, apperror.ErrCodeDBError)
}

func TestCreateCategorySuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _ := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodPost, "/admin/dish-category", `{"name":"套餐"}`, nil)
	h.CreateCategory(c)
	assertSuccess(t, w)
}

func TestCreateCategoryBindFail(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _ := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodPost, "/admin/dish-category", `{}`, nil)
	h.CreateCategory(c)
	assertError(t, w, http.StatusBadRequest, apperror.ErrCodeInvalidParam)
}

func TestUpdateCategoryInvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _ := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodPut, "/admin/dish-category/0", `{"name":"x"}`, gin.Params{{Key: "id", Value: "0"}})
	h.UpdateCategory(c)
	assertError(t, w, http.StatusBadRequest, apperror.ErrCodeInvalidParam)
}

func TestUpdateCategorySuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _ := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodPut, "/admin/dish-category/1", `{"name":"x"}`, gin.Params{{Key: "id", Value: "1"}})
	h.UpdateCategory(c)
	assertSuccess(t, w)
}

func TestDeleteCategoryInvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _ := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodDelete, "/admin/dish-category/0", "", gin.Params{{Key: "id", Value: "0"}})
	h.DeleteCategory(c)
	assertError(t, w, http.StatusBadRequest, apperror.ErrCodeInvalidParam)
}

func TestDeleteCategorySuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _ := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodDelete, "/admin/dish-category/1", "", gin.Params{{Key: "id", Value: "1"}})
	h.DeleteCategory(c)
	assertSuccess(t, w)
}

// ---------- 菜品 ----------

func TestListDishesSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := &stubDBRepo{listDishesFn: func(ctx context.Context, f canteenDB.DishFilter) (int64, []canteenDB.DishRow, error) {
		return 1, []canteenDB.DishRow{{Dish: canteenDB.Dish{ID: 1, Name: "红烧肉"}}}, nil
	}}
	h, _ := newHandlers(db, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodGet, "/admin/dish", "", nil)
	h.ListDishes(c)
	assertSuccess(t, w)
}

func TestListDishesInvalidPrice(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _ := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodGet, "/admin/dish?price_min=abc", "", nil)
	h.ListDishes(c)
	assertError(t, w, http.StatusBadRequest, apperror.ErrCodeInvalidParam)
}

func TestListDishesDBError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := &stubDBRepo{listDishesFn: func(ctx context.Context, f canteenDB.DishFilter) (int64, []canteenDB.DishRow, error) {
		return 0, nil, errors.New("db down")
	}}
	h, _ := newHandlers(db, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodGet, "/admin/dish", "", nil)
	h.ListDishes(c)
	assertError(t, w, http.StatusInternalServerError, apperror.ErrCodeDBError)
}

func TestCreateDishSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := &stubDBRepo{getWindowByIDFn: func(ctx context.Context, id int) (*canteenDB.Window, error) {
		return &canteenDB.Window{ID: id}, nil
	}}
	h, _ := newHandlers(db, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodPost, "/admin/dish", `{"window_id":1,"name":"红烧肉","price":12.5}`, nil)
	h.CreateDish(c)
	assertSuccess(t, w)
}

func TestCreateDishBindFail(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _ := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodPost, "/admin/dish", `{}`, nil)
	h.CreateDish(c)
	assertError(t, w, http.StatusBadRequest, apperror.ErrCodeInvalidParam)
}

func TestCreateDishWindowNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := &stubDBRepo{getWindowByIDFn: func(ctx context.Context, id int) (*canteenDB.Window, error) {
		return nil, dbutil.ErrNotFound
	}}
	h, _ := newHandlers(db, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodPost, "/admin/dish", `{"window_id":99,"name":"红烧肉","price":12.5}`, nil)
	h.CreateDish(c)
	assertError(t, w, http.StatusInternalServerError, apperror.ErrCodeDBError)
}

func TestUpdateDishInvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _ := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodPut, "/admin/dish/0", `{"name":"x"}`, gin.Params{{Key: "id", Value: "0"}})
	h.UpdateDish(c)
	assertError(t, w, http.StatusBadRequest, apperror.ErrCodeInvalidParam)
}

func TestUpdateDishSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _ := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodPut, "/admin/dish/1", `{"name":"x"}`, gin.Params{{Key: "id", Value: "1"}})
	h.UpdateDish(c)
	assertSuccess(t, w)
}

func TestDeleteDishInvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _ := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodDelete, "/admin/dish/0", "", gin.Params{{Key: "id", Value: "0"}})
	h.DeleteDish(c)
	assertError(t, w, http.StatusBadRequest, apperror.ErrCodeInvalidParam)
}

func TestDeleteDishSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _ := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodDelete, "/admin/dish/1", "", gin.Params{{Key: "id", Value: "1"}})
	h.DeleteDish(c)
	assertSuccess(t, w)
}

func TestBatchCreateDishesSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := &stubDBRepo{getWindowByIDFn: func(ctx context.Context, id int) (*canteenDB.Window, error) {
		return &canteenDB.Window{ID: id}, nil
	}}
	h, _ := newHandlers(db, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodPost, "/admin/dish/batch", `{"window_id":1,"dishes":[{"name":"A","price":5}]}`, nil)
	h.BatchCreateDishes(c)
	assertSuccess(t, w)
}

func TestBatchCreateDishesEmpty(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, _ := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodPost, "/admin/dish/batch", `{"window_id":1,"dishes":[]}`, nil)
	h.BatchCreateDishes(c)
	assertError(t, w, http.StatusBadRequest, apperror.ErrCodeInvalidParam)
}

// ---------- 比价 ----------

func TestCompareSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := &stubDBRepo{compareDishesFn: func(ctx context.Context, campusID, canteenID, categoryID int, keyword string, page, size int, order string) ([]canteenDB.CompareDishRow, error) {
		return []canteenDB.CompareDishRow{{DishRow: canteenDB.DishRow{Dish: canteenDB.Dish{ID: 1, Name: "红烧肉"}}, TotalCount: 1}}, nil
	}}
	h, _ := newHandlers(db, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodGet, "/canteen/compare", "", nil)
	h.Compare(c)
	assertSuccess(t, w)
}

func TestCompareDBError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := &stubDBRepo{compareDishesFn: func(ctx context.Context, campusID, canteenID, categoryID int, keyword string, page, size int, order string) ([]canteenDB.CompareDishRow, error) {
		return nil, errors.New("db down")
	}}
	h, _ := newHandlers(db, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodGet, "/canteen/compare", "", nil)
	h.Compare(c)
	assertError(t, w, http.StatusInternalServerError, apperror.ErrCodeDBError)
}

// ---------- 评论：发表 / 列表 / 删除 ----------

func TestCreateCommentSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := &stubDBRepo{getWindowByIDFn: func(ctx context.Context, id int) (*canteenDB.Window, error) {
		return &canteenDB.Window{ID: id}, nil
	}}
	_, ch := newHandlers(db, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodPost, "/canteen/window/1/comments", `{"content":"好吃"}`, gin.Params{{Key: "id", Value: "1"}})
	setUserID(c, "42")
	ch.CreateComment(c)
	assertSuccess(t, w)
}

func TestCreateCommentInvalidWindowID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	_, ch := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodPost, "/canteen/window/0/comments", `{"content":"x"}`, gin.Params{{Key: "id", Value: "0"}})
	setUserID(c, "42")
	ch.CreateComment(c)
	assertError(t, w, http.StatusBadRequest, apperror.ErrCodeInvalidParam)
}

func TestCreateCommentUnauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	_, ch := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodPost, "/canteen/window/1/comments", `{"content":"x"}`, gin.Params{{Key: "id", Value: "1"}})
	ch.CreateComment(c)
	assertError(t, w, http.StatusBadRequest, apperror.ErrCodeInvalidUserID)
}

func TestCreateCommentBindFail(t *testing.T) {
	gin.SetMode(gin.TestMode)
	_, ch := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodPost, "/canteen/window/1/comments", `{}`, gin.Params{{Key: "id", Value: "1"}})
	setUserID(c, "42")
	ch.CreateComment(c)
	assertError(t, w, http.StatusBadRequest, apperror.ErrCodeInvalidParam)
}

func TestCreateCommentWindowNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := &stubDBRepo{getWindowByIDFn: func(ctx context.Context, id int) (*canteenDB.Window, error) {
		return nil, dbutil.ErrNotFound
	}}
	_, ch := newHandlers(db, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodPost, "/canteen/window/99/comments", `{"content":"x"}`, gin.Params{{Key: "id", Value: "99"}})
	setUserID(c, "42")
	ch.CreateComment(c)
	assertError(t, w, http.StatusBadRequest, apperror.ErrCodeBadRequest)
}

func TestListCommentsSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cr := &stubCommentRepo{listByWindowFn: func(ctx context.Context, windowID, page, size int) (int64, []commentDB.Comment, error) {
		return 1, []commentDB.Comment{{ID: 1, UserID: 42, Content: "好吃", Status: commentDB.CommentStatusApproved}}, nil
	}}
	_, ch := newHandlers(&stubDBRepo{}, cr, &stubUserRepo{})
	c, w := newGin(t, http.MethodGet, "/canteen/window/1/comments", "", gin.Params{{Key: "id", Value: "1"}})
	ch.ListComments(c)
	assertSuccess(t, w)
}

func TestListCommentsInvalidWindowID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	_, ch := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodGet, "/canteen/window/0/comments", "", gin.Params{{Key: "id", Value: "0"}})
	ch.ListComments(c)
	assertError(t, w, http.StatusBadRequest, apperror.ErrCodeInvalidParam)
}

func TestListCommentsDBError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cr := &stubCommentRepo{listByWindowFn: func(ctx context.Context, windowID, page, size int) (int64, []commentDB.Comment, error) {
		return 0, nil, errors.New("db down")
	}}
	_, ch := newHandlers(&stubDBRepo{}, cr, &stubUserRepo{})
	c, w := newGin(t, http.MethodGet, "/canteen/window/1/comments", "", gin.Params{{Key: "id", Value: "1"}})
	ch.ListComments(c)
	assertError(t, w, http.StatusInternalServerError, apperror.ErrCodeDBError)
}

func TestDeleteCommentSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cr := &stubCommentRepo{deleteFn: func(ctx context.Context, commentID, userID int) (int64, error) {
		return 1, nil
	}}
	_, ch := newHandlers(&stubDBRepo{}, cr, &stubUserRepo{})
	c, w := newGin(t, http.MethodDelete, "/canteen/window/1/comments/5", "", gin.Params{{Key: "id", Value: "1"}, {Key: "commentId", Value: "5"}})
	setUserID(c, "42")
	ch.DeleteComment(c)
	assertSuccess(t, w)
}

func TestDeleteCommentUnauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	_, ch := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodDelete, "/canteen/window/1/comments/5", "", gin.Params{{Key: "id", Value: "1"}, {Key: "commentId", Value: "5"}})
	ch.DeleteComment(c)
	assertError(t, w, http.StatusBadRequest, apperror.ErrCodeInvalidUserID)
}

func TestDeleteCommentNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cr := &stubCommentRepo{deleteFn: func(ctx context.Context, commentID, userID int) (int64, error) {
		return 0, nil
	}}
	_, ch := newHandlers(&stubDBRepo{}, cr, &stubUserRepo{})
	c, w := newGin(t, http.MethodDelete, "/canteen/window/1/comments/5", "", gin.Params{{Key: "id", Value: "1"}, {Key: "commentId", Value: "5"}})
	setUserID(c, "42")
	ch.DeleteComment(c)
	assertError(t, w, http.StatusBadRequest, apperror.ErrCodeBadRequest)
}

// ---------- 评论：管理端 ----------

func TestAdminDeleteCommentSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cr := &stubCommentRepo{deleteByIDFn: func(ctx context.Context, commentID int) (int64, error) {
		return 1, nil
	}}
	_, ch := newHandlers(&stubDBRepo{}, cr, &stubUserRepo{})
	c, w := newGin(t, http.MethodDelete, "/admin/window/1/comments/5", "", gin.Params{{Key: "commentId", Value: "5"}})
	ch.AdminDeleteComment(c)
	assertSuccess(t, w)
}

func TestAdminDeleteCommentInvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	_, ch := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodDelete, "/admin/window/1/comments/0", "", gin.Params{{Key: "commentId", Value: "0"}})
	ch.AdminDeleteComment(c)
	assertError(t, w, http.StatusBadRequest, apperror.ErrCodeInvalidParam)
}

func TestAdminApproveCommentSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cr := &stubCommentRepo{approveFn: func(ctx context.Context, commentID, status int) (int64, error) {
		return 1, nil
	}}
	_, ch := newHandlers(&stubDBRepo{}, cr, &stubUserRepo{})
	c, w := newGin(t, http.MethodPost, "/admin/window/1/comments/5/approve", `{"status":1}`, gin.Params{{Key: "commentId", Value: "5"}})
	ch.AdminApproveComment(c)
	assertSuccess(t, w)
}

func TestAdminApproveCommentBindFail(t *testing.T) {
	gin.SetMode(gin.TestMode)
	_, ch := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	c, w := newGin(t, http.MethodPost, "/admin/window/1/comments/5/approve", `{}`, gin.Params{{Key: "commentId", Value: "5"}})
	ch.AdminApproveComment(c)
	assertError(t, w, http.StatusBadRequest, apperror.ErrCodeInvalidParam)
}

func TestAdminApproveCommentNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cr := &stubCommentRepo{approveFn: func(ctx context.Context, commentID, status int) (int64, error) {
		return 0, nil
	}}
	_, ch := newHandlers(&stubDBRepo{}, cr, &stubUserRepo{})
	c, w := newGin(t, http.MethodPost, "/admin/window/1/comments/5/approve", `{"status":1}`, gin.Params{{Key: "commentId", Value: "5"}})
	ch.AdminApproveComment(c)
	assertError(t, w, http.StatusBadRequest, apperror.ErrCodeBadRequest)
}

func TestAdminListCommentsSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cr := &stubCommentRepo{
		adminCountFn: func(ctx context.Context, statusFilter string) (int64, error) { return 1, nil },
		adminListFn: func(ctx context.Context, statusFilter string, page, size int) ([]commentDB.AdminCommentRow, error) {
			return []commentDB.AdminCommentRow{{Comment: commentDB.Comment{ID: 1, UserID: 42, Content: "x"}}}, nil
		},
	}
	_, ch := newHandlers(&stubDBRepo{}, cr, &stubUserRepo{})
	c, w := newGin(t, http.MethodGet, "/admin/comments", "", nil)
	ch.AdminListComments(c)
	assertSuccess(t, w)
}

func TestAdminListCommentsDBError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cr := &stubCommentRepo{adminCountFn: func(ctx context.Context, statusFilter string) (int64, error) {
		return 0, errors.New("db down")
	}}
	_, ch := newHandlers(&stubDBRepo{}, cr, &stubUserRepo{})
	c, w := newGin(t, http.MethodGet, "/admin/comments", "", nil)
	ch.AdminListComments(c)
	assertError(t, w, http.StatusInternalServerError, apperror.ErrCodeDBError)
}

// ---------- 评论：随机 ----------

func TestRandomCommentsSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cr := &stubCommentRepo{randomFn: func(ctx context.Context, limit int) ([]commentDB.RandomCommentRow, error) {
		return []commentDB.RandomCommentRow{{Comment: commentDB.Comment{ID: 1, Content: "好吃"}}}, nil
	}}
	_, ch := newHandlers(&stubDBRepo{}, cr, &stubUserRepo{})
	c, w := newGin(t, http.MethodGet, "/canteen/comments/random", "", nil)
	ch.RandomComments(c)
	assertSuccess(t, w)
}

func TestRandomCommentsDBError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cr := &stubCommentRepo{randomFn: func(ctx context.Context, limit int) ([]commentDB.RandomCommentRow, error) {
		return nil, errors.New("db down")
	}}
	_, ch := newHandlers(&stubDBRepo{}, cr, &stubUserRepo{})
	c, w := newGin(t, http.MethodGet, "/canteen/comments/random", "", nil)
	ch.RandomComments(c)
	assertError(t, w, http.StatusInternalServerError, apperror.ErrCodeDBError)
}

// ---------- 路由注册 ----------

// TestRegisterRoutes 路由可达：注册后各路由存在于路由表。
func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h, ch := newHandlers(&stubDBRepo{}, &stubCommentRepo{}, &stubUserRepo{})
	r := gin.New()
	RegisterRoutes(h, ch)(r)

	routes := make(map[string]bool)
	for _, rt := range r.Routes() {
		routes[rt.Method+" "+rt.Path] = true
	}
	assert.True(t, routes["GET /admin/window"], "缺少 GET /admin/window 路由")
	assert.True(t, routes["POST /admin/dish"], "缺少 POST /admin/dish 路由")
	assert.True(t, routes["GET /admin/comments"], "缺少 GET /admin/comments 路由")
	assert.True(t, routes["GET /canteen/dishes"], "缺少 GET /canteen/dishes 路由")
	assert.True(t, routes["GET /canteen/windows"], "缺少 GET /canteen/windows 路由")
	assert.True(t, routes["GET /canteen/categories"], "缺少 GET /canteen/categories 路由")
	assert.True(t, routes["GET /canteen/compare"], "缺少 GET /canteen/compare 路由")
	assert.True(t, routes["GET /canteen/window/:id/comments"], "缺少 GET /canteen/window/:id/comments 路由")
	assert.True(t, routes["POST /canteen/window/:id/comments"], "缺少 POST /canteen/window/:id/comments 路由")
	assert.True(t, routes["GET /canteen/comments/random"], "缺少 GET /canteen/comments/random 路由")
}
