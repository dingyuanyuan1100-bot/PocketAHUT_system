package interfaces

import (
	"github.com/domye/campus/pkg/dbutil"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/credential"
	dormApp "github.com/domye/campus/internal/dorm/application"
	dormDomain "github.com/domye/campus/internal/dorm/domain"
	"github.com/domye/campus/internal/shared/oplog"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
	dormDB "github.com/domye/campus/storage/database/dorm"
	
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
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

// TestMain 初始化测试配置：加解密子系统密码与路由中间件均依赖 config。
func TestMain(m *testing.M) {
	config.SetForTesting(config.Config{
		App:      config.AppConfig{ConfigVersion: "test", GinMode: gin.TestMode, LogDir: "./logs"},
		Auth:     config.AuthConfig{JWTSecret: "test-secret", AdminSecret: "test-admin"},
		Database: config.DatabaseConfig{DSN: "test-dsn", SysPasswordEncryptKey: "test-dorm-key"},
		Dorm:     config.DormConfig{TaskID: "task-1"},
	})
	os.Exit(m.Run())
}

// encryptPwd 用真实加密实现生成密文，保证解密路径真实可达。
func encryptPwd(t *testing.T, plain string) string {
	t.Helper()
	enc, err := credential.EncryptSysPassword(plain)
	require.NoError(t, err)
	return enc
}

// ---------- 测试替身 ----------

// stubRecorder 记录登录日志的 Recorder 替身。仅串行使用。
type stubRecorder struct{}

func (r *stubRecorder) RecordLogin(p *oplog.LoginParams) {}
func (r *stubRecorder) RecordOp(p *oplog.OpParams)       {}

var _ oplog.Recorder = (*stubRecorder)(nil)

// stubDormGateway 可配置的晚寝网关替身。
type stubDormGateway struct {
	loginResp *dormDomain.DormLoginResponse
	loginErr  error
	doFunc    func(ctx context.Context, token, method, path string, params map[string]string, body any, result any) (int, error)
}

func (g *stubDormGateway) DormLogin(ctx context.Context, account, password string) (*dormDomain.DormLoginResponse, error) {
	return g.loginResp, g.loginErr
}

func (g *stubDormGateway) DoSignedRequest(ctx context.Context, token, method, path string, params map[string]string, body any, result any) (int, error) {
	return g.doFunc(ctx, token, method, path, params, body, result)
}

var _ dormApp.DormGateway = (*stubDormGateway)(nil)

// stubDormRepo 可配置的宿舍绑定仓储替身。
type stubDormRepo struct {
	binding   *dormDB.DormBinding
	getErr    error
	upsertErr error
	deleteErr error
}

func (s *stubDormRepo) GetDormBindingByUserID(ctx context.Context, userID int) (*dormDB.DormBinding, error) {
	return s.binding, s.getErr
}
func (s *stubDormRepo) UpsertDormBinding(ctx context.Context, b *dormDB.DormBinding) error {
	return s.upsertErr
}
func (s *stubDormRepo) DeleteDormBinding(ctx context.Context, userID int) error { return s.deleteErr }

var _ dormDB.DormRepoInterface = (*stubDormRepo)(nil)

// stubExtSysUserRepo 可配置的外部系统绑定仓储替身（仅登记用到的三个方法）。
type stubExtSysUserRepo struct {
	sysUser *credential.BindingInfo
	getErr  error
}

func (s *stubExtSysUserRepo) GetSysUserByUserID(ctx context.Context, userID, sysCode string) (*credential.BindingInfo, error) {
	return s.sysUser, s.getErr
}
func (s *stubExtSysUserRepo) DeleteSysUser(ctx context.Context, userID, sysCode string) error {
	return nil
}
func (s *stubExtSysUserRepo) ListSysUsersByUserID(ctx context.Context, userID string) ([]credential.BindingInfo, error) {
	return nil, nil
}
func (s *stubExtSysUserRepo) UpsertSysUser(ctx context.Context, userID, sysCode, username, password string) error {
	return nil
}
func (s *stubExtSysUserRepo) GetSysUserByUsername(ctx context.Context, username, sysCode string) (*credential.BindingInfo, error) {
	return nil, nil
}
func (s *stubExtSysUserRepo) UpdateVpnEnabled(ctx context.Context, userID, sysCode string, enabled *bool) error {
	return nil
}

// stubSysCredRepo 可配置的子系统凭证缓存仓储替身。
type stubSysCredRepo struct{}

func (s *stubSysCredRepo) Get(ctx context.Context, userID, sysCode string) (*extSysUserCache.SysCredential, error) {
	return nil, nil
}
func (s *stubSysCredRepo) All(ctx context.Context, userID string) (extSysUserCache.SysCredentials, error) {
	return extSysUserCache.SysCredentials{}, nil
}
func (s *stubSysCredRepo) Set(ctx context.Context, userID, sysCode, token string) error { return nil }
func (s *stubSysCredRepo) Delete(ctx context.Context, userID, sysCode string) error     { return nil }
func (s *stubSysCredRepo) SetElectricityCredential(ctx context.Context, cookies map[string]string) error {
	return nil
}

var _ extSysUserCache.SysCredentialRepoInterface = (*stubSysCredRepo)(nil)

// fillField 通过反射路径填充嵌套结构体字段（application 包内的未导出响应类型无法直接引用）。
// 字段不存在或不可设置时静默返回，用于对签入/任务等响应按需填充。
func fillField(result any, path []string, val any) {
	rv := reflect.ValueOf(result)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return
	}
	rv = rv.Elem()
	for _, name := range path {
		if rv.Kind() != reflect.Struct {
			return
		}
		f := rv.FieldByName(name)
		if !f.IsValid() {
			return
		}
		if f.Kind() == reflect.Pointer {
			if f.IsNil() {
				f.Set(reflect.New(f.Type().Elem()))
			}
			f = f.Elem()
		}
		rv = f
	}
	if rv.CanSet() {
		rv.Set(reflect.ValueOf(val))
	}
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

// setSystemCreds 注入子系统凭证到 request context（模拟 SystemCredsMiddleware）。
func setSystemCreds(c *gin.Context, credsMap credential.SystemCredsMap) {
	ctx := credential.WithSystemCredsMap(c.Request.Context(), credsMap)
	c.Request = c.Request.WithContext(ctx)
}

var dormTestCreds = credential.SystemCredsMap{"dorm": {Account: "u",}}

// decodeResp 解析统一响应结构。
func decodeResp(t *testing.T, w *httptest.ResponseRecorder) response.Response {
	t.Helper()
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	return resp
}

// assertErr 断言错误响应：HTTP 状态码与业务错误码一致。
func assertErr(t *testing.T, w *httptest.ResponseRecorder, httpStatus int, code apperror.ErrorCode) {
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

// newTestHandler 构造被测 Handler。
func newTestHandler(gw *stubDormGateway, repo *stubDormRepo, extRepo *stubExtSysUserRepo) *Handler {
	svc := dormApp.NewService(config.GetConfig(), gw, &stubRecorder{}, repo, credential.NewResolver(nil), &stubSysCredRepo{})
	return NewHandler(svc)
}

// ---------- GetBuildings ----------

// TestGetBuildingsSuccess 有效校区返回 200 + Success 结构。
func TestGetBuildingsSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubDormGateway{}, &stubDormRepo{}, &stubExtSysUserRepo{})

	c, w := newGin(t, http.MethodGet, "/dorm/buildings?xiaoqu=NewS", "", nil)
	h.GetBuildings(c)
	assertSuccess(t, w)
}

// TestGetBuildingsMissingXiaoqu 缺少校区参数返回 400 + MISSING_PARAM。
func TestGetBuildingsMissingXiaoqu(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubDormGateway{}, &stubDormRepo{}, &stubExtSysUserRepo{})

	c, w := newGin(t, http.MethodGet, "/dorm/buildings", "", nil)
	h.GetBuildings(c)
	assertErr(t, w, http.StatusBadRequest, apperror.ErrCodeMissingParam)
}

// TestGetBuildingsInvalidXiaoqu 无效校区返回 400 + INVALID_PARAM。
func TestGetBuildingsInvalidXiaoqu(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubDormGateway{}, &stubDormRepo{}, &stubExtSysUserRepo{})

	c, w := newGin(t, http.MethodGet, "/dorm/buildings?xiaoqu=Unknown", "", nil)
	h.GetBuildings(c)
	assertErr(t, w, http.StatusBadRequest, apperror.ErrCodeInvalidParam)
}

// ---------- BindDormRoom ----------

// TestBindDormRoomSuccess 成功路径：返回 200 + Success 结构。
func TestBindDormRoomSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubDormGateway{}, &stubDormRepo{}, &stubExtSysUserRepo{})

	c, w := newGin(t, http.MethodPost, "/dorm/bind", `{"xiaoqu":"NewS","ld_id":"10","room_no":"301"}`, nil)
	setUserID(c, "42")
	h.BindDormRoom(c)
	assertSuccess(t, w)
}

// TestBindDormRoomInvalidUserID 用户 ID 非数字时返回 400 + INVALID_USER_ID。
func TestBindDormRoomInvalidUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubDormGateway{}, &stubDormRepo{}, &stubExtSysUserRepo{})

	c, w := newGin(t, http.MethodPost, "/dorm/bind", `{"xiaoqu":"NewS","ld_id":"10","room_no":"301"}`, nil)
	setUserID(c, "not-a-number")
	h.BindDormRoom(c)
	assertErr(t, w, http.StatusBadRequest, apperror.ErrCodeInvalidUserID)
}

// TestBindDormRoomInvalidParam 房间号非 3 位时返回 400 + INVALID_PARAM。
func TestBindDormRoomInvalidParam(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubDormGateway{}, &stubDormRepo{}, &stubExtSysUserRepo{})

	c, w := newGin(t, http.MethodPost, "/dorm/bind", `{"xiaoqu":"NewS","ld_id":"10","room_no":"30"}`, nil)
	setUserID(c, "42")
	h.BindDormRoom(c)
	assertErr(t, w, http.StatusBadRequest, apperror.ErrCodeInvalidParam)
}

// TestBindDormRoomDBError 落库失败时返回 500 + DB_ERROR。
func TestBindDormRoomDBError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubDormGateway{}, &stubDormRepo{upsertErr: errors.New("db down")}, &stubExtSysUserRepo{})

	c, w := newGin(t, http.MethodPost, "/dorm/bind", `{"xiaoqu":"NewS","ld_id":"10","room_no":"301"}`, nil)
	setUserID(c, "42")
	h.BindDormRoom(c)
	assertErr(t, w, http.StatusInternalServerError, apperror.ErrCodeDBError)
}

// ---------- GetDormBinding ----------

// TestGetDormBindingSuccess 成功路径：返回 200 + Success 结构。
func TestGetDormBindingSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &stubDormRepo{binding: &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}}
	h := newTestHandler(&stubDormGateway{}, repo, &stubExtSysUserRepo{})

	c, w := newGin(t, http.MethodGet, "/dorm/binding", "", nil)
	setUserID(c, "42")
	h.GetDormBinding(c)
	assertSuccess(t, w)
}

// TestGetDormBindingNotBound 未绑定时返回 400 + NOT_BOUND。
func TestGetDormBindingNotBound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &stubDormRepo{getErr: dbutil.ErrNotFound}
	h := newTestHandler(&stubDormGateway{}, repo, &stubExtSysUserRepo{})

	c, w := newGin(t, http.MethodGet, "/dorm/binding", "", nil)
	setUserID(c, "42")
	h.GetDormBinding(c)
	assertErr(t, w, http.StatusBadRequest, apperror.ErrCodeNotBound)
}

// ---------- DeleteDormBinding ----------

// TestDeleteDormBindingSuccess 成功路径：返回 200。
func TestDeleteDormBindingSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubDormGateway{}, &stubDormRepo{}, &stubExtSysUserRepo{})

	c, w := newGin(t, http.MethodDelete, "/dorm/binding", "", nil)
	setUserID(c, "42")
	h.DeleteDormBinding(c)
	assertSuccess(t, w)
}

// TestDeleteDormBindingInvalidUserID 用户 ID 非数字时返回 400 + INVALID_USER_ID。
func TestDeleteDormBindingInvalidUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubDormGateway{}, &stubDormRepo{}, &stubExtSysUserRepo{})

	c, w := newGin(t, http.MethodDelete, "/dorm/binding", "", nil)
	setUserID(c, "not-a-number")
	h.DeleteDormBinding(c)
	assertErr(t, w, http.StatusBadRequest, apperror.ErrCodeInvalidUserID)
}

// ---------- GetDormTaskInfo ----------

// TestGetDormTaskInfoUnauthorized 未登录（无 userID）返回 401 + UNAUTHORIZED。
func TestGetDormTaskInfoUnauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubDormGateway{}, &stubDormRepo{}, &stubExtSysUserRepo{})

	c, w := newGin(t, http.MethodGet, "/dorm/task", "", nil)
	h.GetDormTaskInfo(c)
	assertErr(t, w, http.StatusUnauthorized, apperror.ErrCodeUnauthorized)
}

// TestGetDormTaskInfoSuccess 成功路径：返回 200 + 任务信息。
func TestGetDormTaskInfoSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	gw := &stubDormGateway{
		loginResp: &dormDomain.DormLoginResponse{RefreshToken: "rt"},
		doFunc: func(ctx context.Context, token, method, path string, params map[string]string, body any, result any) (int, error) {
			fillField(result, []string{"Data", "DormitoryRegisterVO"}, dormApp.DormTaskInfo{RoomID: "room1"})
			return 200, nil
		},
	}
	extRepo := &stubExtSysUserRepo{sysUser: &credential.BindingInfo{Username: "stu1",}}
	h := newTestHandler(gw, &stubDormRepo{}, extRepo)

	c, w := newGin(t, http.MethodGet, "/dorm/task", "", nil)
	setUserID(c, "u1")
	setSystemCreds(c, dormTestCreds)
	h.GetDormTaskInfo(c)
	assertSuccess(t, w)
}

// TestGetDormTaskInfoUpstreamError 上游查询失败返回 500 + UPSTREAM_ERROR。
func TestGetDormTaskInfoUpstreamError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	gw := &stubDormGateway{
		loginResp: &dormDomain.DormLoginResponse{RefreshToken: "rt"},
		doFunc: func(ctx context.Context, token, method, path string, params map[string]string, body any, result any) (int, error) {
			return 0, errors.New("upstream down")
		},
	}
	extRepo := &stubExtSysUserRepo{sysUser: &credential.BindingInfo{Username: "stu1",}}
	h := newTestHandler(gw, &stubDormRepo{}, extRepo)

	c, w := newGin(t, http.MethodGet, "/dorm/task", "", nil)
	setUserID(c, "u1")
	setSystemCreds(c, dormTestCreds)
	h.GetDormTaskInfo(c)
	assertErr(t, w, http.StatusInternalServerError, apperror.ErrCodeUpstreamError)
}

// ---------- GetDormSignRecords ----------

// TestGetDormSignRecordsUnauthorized 未登录（无 userID）返回 401 + UNAUTHORIZED。
func TestGetDormSignRecordsUnauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubDormGateway{}, &stubDormRepo{}, &stubExtSysUserRepo{})

	c, w := newGin(t, http.MethodGet, "/dorm/sign-records", "", nil)
	h.GetDormSignRecords(c)
	assertErr(t, w, http.StatusUnauthorized, apperror.ErrCodeUnauthorized)
}

// TestGetDormSignRecordsSuccess 成功路径：只返回日期与状态两个字段。
func TestGetDormSignRecordsSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	gw := &stubDormGateway{
		loginResp: &dormDomain.DormLoginResponse{RefreshToken: "rt"},
		doFunc: func(ctx context.Context, token, method, path string, params map[string]string, body any, result any) (int, error) {
			if strings.Contains(path, "getListForApp") {
				fillField(result, []string{"Data", "Records"}, []dormApp.DormSignRecordItem{
					{SignDate: "2026-09-11", SignStatusName: "未签"},
				})
			}
			return 200, nil
		},
	}
	extRepo := &stubExtSysUserRepo{sysUser: &credential.BindingInfo{Username: "stu1",}}
	h := newTestHandler(gw, &stubDormRepo{}, extRepo)

	c, w := newGin(t, http.MethodGet, "/dorm/sign-records", "", nil)
	setUserID(c, "u1")
	setSystemCreds(c, dormTestCreds)
	h.GetDormSignRecords(c)
	assertSuccess(t, w)
	assert.Contains(t, w.Body.String(), `"signDate":"2026-09-11"`)
	assert.Contains(t, w.Body.String(), `"signStatusName":"未签"`)
}

// TestGetDormSignRecordsUpstreamFail 上游失败映射为 500 + UPSTREAM_ERROR。
func TestGetDormSignRecordsUpstreamFail(t *testing.T) {
	gin.SetMode(gin.TestMode)
	gw := &stubDormGateway{
		loginResp: &dormDomain.DormLoginResponse{RefreshToken: "rt"},
		doFunc: func(ctx context.Context, token, method, path string, params map[string]string, body any, result any) (int, error) {
			return 0, errors.New("upstream down")
		},
	}
	extRepo := &stubExtSysUserRepo{sysUser: &credential.BindingInfo{Username: "stu1",}}
	h := newTestHandler(gw, &stubDormRepo{}, extRepo)

	c, w := newGin(t, http.MethodGet, "/dorm/sign-records", "", nil)
	setUserID(c, "u1")
	setSystemCreds(c, dormTestCreds)
	h.GetDormSignRecords(c)
	assertErr(t, w, http.StatusInternalServerError, apperror.ErrCodeUpstreamError)
}

// ---------- GetDormSignStatus ----------

// TestGetDormSignStatusUnauthorized 未登录（无 userID）返回 401 + UNAUTHORIZED。
func TestGetDormSignStatusUnauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubDormGateway{}, &stubDormRepo{}, &stubExtSysUserRepo{})

	c, w := newGin(t, http.MethodGet, "/dorm/sign-status", "", nil)
	h.GetDormSignStatus(c)
	assertErr(t, w, http.StatusUnauthorized, apperror.ErrCodeUnauthorized)
}

// TestGetDormSignStatusSuccess 成功路径：只返回 signStatusName。
func TestGetDormSignStatusSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	gw := &stubDormGateway{
		loginResp: &dormDomain.DormLoginResponse{RefreshToken: "rt"},
		doFunc: func(ctx context.Context, token, method, path string, params map[string]string, body any, result any) (int, error) {
			if strings.Contains(path, "getOne") {
				fillField(result, []string{"Data", "SignStatusName"}, "未签")
			}
			return 200, nil
		},
	}
	extRepo := &stubExtSysUserRepo{sysUser: &credential.BindingInfo{Username: "stu1",}}
	h := newTestHandler(gw, &stubDormRepo{}, extRepo)

	c, w := newGin(t, http.MethodGet, "/dorm/sign-status", "", nil)
	setUserID(c, "u1")
	setSystemCreds(c, dormTestCreds)
	h.GetDormSignStatus(c)
	assertSuccess(t, w)
	assert.Contains(t, w.Body.String(), `"signStatusName":"未签"`)
}

// TestGetDormSignStatusUpstreamFail 上游失败映射为 500 + UPSTREAM_ERROR。
func TestGetDormSignStatusUpstreamFail(t *testing.T) {
	gin.SetMode(gin.TestMode)
	gw := &stubDormGateway{
		loginResp: &dormDomain.DormLoginResponse{RefreshToken: "rt"},
		doFunc: func(ctx context.Context, token, method, path string, params map[string]string, body any, result any) (int, error) {
			return 0, errors.New("upstream down")
		},
	}
	extRepo := &stubExtSysUserRepo{sysUser: &credential.BindingInfo{Username: "stu1",}}
	h := newTestHandler(gw, &stubDormRepo{}, extRepo)

	c, w := newGin(t, http.MethodGet, "/dorm/sign-status", "", nil)
	setUserID(c, "u1")
	setSystemCreds(c, dormTestCreds)
	h.GetDormSignStatus(c)
	assertErr(t, w, http.StatusInternalServerError, apperror.ErrCodeUpstreamError)
}

// ---------- DoDormSign ----------

// TestDoDormSignUnauthorized 未登录（无 userID）返回 401 + UNAUTHORIZED。
func TestDoDormSignUnauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubDormGateway{}, &stubDormRepo{}, &stubExtSysUserRepo{})

	c, w := newGin(t, http.MethodPost, "/dorm/sign", "", nil)
	h.DoDormSign(c)
	assertErr(t, w, http.StatusUnauthorized, apperror.ErrCodeUnauthorized)
}

// TestDoDormSignSuccess 签到成功：返回 200 + Success 结构。
func TestDoDormSignSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	gw := &stubDormGateway{
		loginResp: &dormDomain.DormLoginResponse{RefreshToken: "rt"},
		doFunc: func(ctx context.Context, token, method, path string, params map[string]string, body any, result any) (int, error) {
			if strings.Contains(path, "dormSignRecord") {
				fillField(result, []string{"Success"}, true)
				fillField(result, []string{"Msg"}, "ok")
			}
			return 200, nil
		},
	}
	extRepo := &stubExtSysUserRepo{sysUser: &credential.BindingInfo{Username: "stu1",}}
	h := newTestHandler(gw, &stubDormRepo{}, extRepo)

	c, w := newGin(t, http.MethodPost, "/dorm/sign", "", nil)
	setUserID(c, "u1")
	setSystemCreds(c, dormTestCreds)
	h.DoDormSign(c)
	assertSuccess(t, w)
}

// TestDoDormSignFail 签到结果为失败时映射为 500 + UPSTREAM_ERROR。
func TestDoDormSignFail(t *testing.T) {
	gin.SetMode(gin.TestMode)
	gw := &stubDormGateway{
		loginResp: &dormDomain.DormLoginResponse{RefreshToken: "rt"},
		doFunc: func(ctx context.Context, token, method, path string, params map[string]string, body any, result any) (int, error) {
			if strings.Contains(path, "dormSignRecord") {
				fillField(result, []string{"Success"}, false)
				fillField(result, []string{"Msg"}, "fail")
			}
			return 200, nil
		},
	}
	extRepo := &stubExtSysUserRepo{sysUser: &credential.BindingInfo{Username: "stu1",}}
	h := newTestHandler(gw, &stubDormRepo{}, extRepo)

	c, w := newGin(t, http.MethodPost, "/dorm/sign", "", nil)
	setUserID(c, "u1")
	setSystemCreds(c, dormTestCreds)
	h.DoDormSign(c)
	assertErr(t, w, http.StatusInternalServerError, apperror.ErrCodeUpstreamError)
}

// ---------- 路由注册 ----------

// TestRegisterRoutes 路由可达：注册后各路由存在于路由表。
func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := newTestHandler(&stubDormGateway{}, &stubDormRepo{}, &stubExtSysUserRepo{})
	r := gin.New()
	RegisterRoutes(h)(r)

	routes := make(map[string]bool)
	for _, rt := range r.Routes() {
		routes[rt.Method+" "+rt.Path] = true
	}
	assert.True(t, routes["GET /dorm/buildings"], "缺少 GET /dorm/buildings 路由")
	assert.True(t, routes["POST /dorm/bind"], "缺少 POST /dorm/bind 路由")
	assert.True(t, routes["GET /dorm/binding"], "缺少 GET /dorm/binding 路由")
	assert.True(t, routes["DELETE /dorm/binding"], "缺少 DELETE /dorm/binding 路由")
	assert.True(t, routes["GET /dorm/task"], "缺少 GET /dorm/task 路由")
	assert.True(t, routes["GET /dorm/sign-records"], "缺少 GET /dorm/sign-records 路由")
	assert.True(t, routes["GET /dorm/sign-status"], "缺少 GET /dorm/sign-status 路由")
	assert.True(t, routes["POST /dorm/sign"], "缺少 POST /dorm/sign 路由")
}
