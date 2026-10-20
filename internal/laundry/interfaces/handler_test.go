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

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/laundry/application"
	"github.com/domye/campus/internal/laundry/domain"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/response"
	dormDB "github.com/domye/campus/storage/database/dorm"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestMain 初始化测试配置：路由注册时 Auth/APIRateLimit 会读取 config。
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

// stubGateway 可编程的洗衣机网关替身。
type stubGateway struct {
	queryFunc func(ctx context.Context, positionID string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error)
}

func (g *stubGateway) QueryLaundryDevices(ctx context.Context, positionID string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
	return g.queryFunc(ctx, positionID, page, pageSize, floorCode)
}

var _ application.Gateway = (*stubGateway)(nil)

// stubDormRepo 可配置的宿舍绑定仓储替身（仅实现 handler 链路用到的三个方法）。
type stubDormRepo struct {
	binding *dormDB.DormBinding
	err     error
}

func (s *stubDormRepo) GetDormBindingByUserID(ctx context.Context, userID int) (*dormDB.DormBinding, error) {
	return s.binding, s.err
}
func (s *stubDormRepo) UpsertDormBinding(ctx context.Context, b *dormDB.DormBinding) error {
	return nil
}
func (s *stubDormRepo) DeleteDormBinding(ctx context.Context, userID int) error { return nil }

var _ dormDB.DormRepoInterface = (*stubDormRepo)(nil)

// deviceResp 构造一条设备查询响应。
func deviceResp(items []domain.LaundryDeviceItem) *domain.LaundryDeviceQueryResponse {
	return &domain.LaundryDeviceQueryResponse{Data: &domain.LaundryDeviceListData{Items: items}}
}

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

// newTestHandler 构造被测 Handler。
func newTestHandler(gw *stubGateway, repo *stubDormRepo) *Handler {
	return NewHandler(application.NewService(gw, nil, repo))
}

// ---------- GetStatusByUser ----------

// TestGetStatusByUserSuccess 成功路径：返回 200 + Success 结构。
func TestGetStatusByUserSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubGateway{queryFunc: func(ctx context.Context, positionID string, page, pageSize int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
		return deviceResp([]domain.LaundryDeviceItem{{ID: 1, Name: "A3-01", State: 1}}), nil
	}}, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}})

	c, w := newGin(t, http.MethodGet, "/laundry", "", nil)
	setUserID(c, "42")
	h.GetStatusByUser(c)

	require.Equal(t, http.StatusOK, w.Code)
	resp := decodeResp(t, w)
	assert.Equal(t, 200, resp.Code)
	assert.Equal(t, "success", resp.Message)
	require.NotNil(t, resp.Data)
}

// TestGetStatusByUserInvalidUserID 用户 ID 非数字时返回 400 + INVALID_USER_ID。
func TestGetStatusByUserInvalidUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubGateway{}, &stubDormRepo{})

	c, w := newGin(t, http.MethodGet, "/laundry", "", nil)
	setUserID(c, "not-a-number")
	h.GetStatusByUser(c)

	require.Equal(t, http.StatusBadRequest, w.Code)
	resp := decodeResp(t, w)
	assert.Equal(t, "INVALID_USER_ID", resp.ErrorCode)
}

// TestGetStatusByUserNotBound 未绑定宿舍时返回 400 + NOT_BOUND。
func TestGetStatusByUserNotBound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubGateway{}, &stubDormRepo{err: dbutil.ErrNotFound})

	c, w := newGin(t, http.MethodGet, "/laundry", "", nil)
	setUserID(c, "42")
	h.GetStatusByUser(c)

	require.Equal(t, http.StatusBadRequest, w.Code)
	resp := decodeResp(t, w)
	assert.Equal(t, "NOT_BOUND", resp.ErrorCode)
}

// TestGetStatusByUserUpstreamError 校区/楼栋不支持时返回 500 + UPSTREAM_ERROR。
func TestGetStatusByUserUpstreamError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubGateway{}, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "05", RoomNo: "301"}})

	c, w := newGin(t, http.MethodGet, "/laundry", "", nil)
	setUserID(c, "42")
	h.GetStatusByUser(c)

	require.Equal(t, http.StatusInternalServerError, w.Code)
	resp := decodeResp(t, w)
	assert.Equal(t, "UPSTREAM_ERROR", resp.ErrorCode)
}

// TestGetStatusByUserPartial 部分楼层失败时返回 502 + PARTIAL 错误码，并带回已得设备数据。
func TestGetStatusByUserPartial(t *testing.T) {
	gin.SetMode(gin.TestMode)
	gw := &stubGateway{queryFunc: func(_ context.Context, _ string, _, _ int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
		if floorCode == "03" {
			return &domain.LaundryDeviceQueryResponse{Data: &domain.LaundryDeviceListData{
				Items: []domain.LaundryDeviceItem{{ID: 1, Name: "A3-01", State: 1}},
			}}, nil
		}
		return nil, errors.New("floor timeout")
	}}
	h := newTestHandler(gw, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}})

	c, w := newGin(t, http.MethodGet, "/laundry", "", nil)
	setUserID(c, "42")
	h.GetStatusByUser(c)

	require.Equal(t, http.StatusBadGateway, w.Code)
	resp := decodeResp(t, w)
	assert.Equal(t, "UPSTREAM_PARTIAL_RESULT", resp.ErrorCode)
	data, ok := resp.Data.(map[string]any)
	require.True(t, ok, "partial 响应必须携带数据，实际: %#v", resp.Data)
	assert.Equal(t, float64(1), data["total"])
}

// ---------- 路由注册 ----------

// TestRegisterRoutes 路由可达：注册后 /laundry GET 存在于路由表。
func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubGateway{}, &stubDormRepo{})
	r := gin.New()
	RegisterRoutes(h)(r)

	routes := make(map[string]bool)
	for _, rt := range r.Routes() {
		routes[rt.Method+" "+rt.Path] = true
	}
	assert.True(t, routes["GET /laundry"], "缺少 GET /laundry 路由")
}

// TestGetStatusByUserFloorParam floor 查询参数被传递到上游楼层码，并在响应中回显楼层。
func TestGetStatusByUserFloorParam(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var got []string
	h := newTestHandler(&stubGateway{queryFunc: func(_ context.Context, _ string, _, _ int, floorCode string) (*domain.LaundryDeviceQueryResponse, error) {
		got = append(got, floorCode)
		return deviceResp(nil), nil
	}}, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}})

	c, w := newGin(t, http.MethodGet, "/laundry?floor=4", "", nil)
	setUserID(c, "42")
	h.GetStatusByUser(c)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, []string{"04", "4"}, got)
	data, ok := decodeResp(t, w).Data.(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "4", data["floor"])
}

// TestGetStatusByUserFloorInvalid floor 越界时返回 400 + INVALID_PARAM。
func TestGetStatusByUserFloorInvalid(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubGateway{}, &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}})

	c, w := newGin(t, http.MethodGet, "/laundry?floor=0", "", nil)
	setUserID(c, "42")
	h.GetStatusByUser(c)

	require.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "INVALID_PARAM", decodeResp(t, w).ErrorCode)
}
