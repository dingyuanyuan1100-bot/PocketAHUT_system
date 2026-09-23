package application

import (
	"context"
	"encoding/hex"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/credential"
	dormDomain "github.com/domye/campus/internal/dorm/domain"
	"github.com/domye/campus/internal/shared/oplog"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/dbutil"
	"github.com/domye/campus/pkg/operationoutcome"
	dormDB "github.com/domye/campus/storage/database/dorm"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestMain 初始化配置：加解密子系统密码依赖 config.GetConfig()，未初始化会 os.Exit(1)。
func TestMain(m *testing.M) {
	config.SetForTesting(config.Config{
		Dorm:     config.DormConfig{TaskID: "task-1"},
		Database: config.DatabaseConfig{SysPasswordEncryptKey: "test-dorm-key"},
	})
	m.Run()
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
type stubRecorder struct {
	loginCalls []oplog.LoginParams
}

func (r *stubRecorder) RecordLogin(p *oplog.LoginParams) { r.loginCalls = append(r.loginCalls, *p) }
func (r *stubRecorder) RecordOp(p *oplog.OpParams)       {}

// lastLogin 返回最近一次登录日志，无则返回 nil。
func (r *stubRecorder) lastLogin() *oplog.LoginParams {
	if len(r.loginCalls) == 0 {
		return nil
	}
	return &r.loginCalls[len(r.loginCalls)-1]
}

// stubDormGateway 可配置的晚寝网关替身。
type stubDormGateway struct {
	loginResp  *dormDomain.DormLoginResponse
	loginErr   error
	doFunc     func(ctx context.Context, token, method, path string, params map[string]string, body any, result any) (int, error)
	loginCalls atomic.Int64
	doCalls    atomic.Int64
}

func (g *stubDormGateway) DormLogin(ctx context.Context, account, password string) (*dormDomain.DormLoginResponse, error) {
	g.loginCalls.Add(1)
	return g.loginResp, g.loginErr
}

func (g *stubDormGateway) DoSignedRequest(ctx context.Context, token, method, path string, params map[string]string, body any, result any) (int, error) {
	g.doCalls.Add(1)
	return g.doFunc(ctx, token, method, path, params, body, result)
}

var _ DormGateway = (*stubDormGateway)(nil)

// stubDormRepo 可配置的宿舍绑定仓储替身。
type stubDormRepo struct {
	binding     *dormDB.DormBinding
	getErr      error
	upsertErr   error
	deleteErr   error
	upsertCalls atomic.Int64
	deleteCalls atomic.Int64
}

func (s *stubDormRepo) GetDormBindingByUserID(ctx context.Context, userID int) (*dormDB.DormBinding, error) {
	return s.binding, s.getErr
}
func (s *stubDormRepo) UpsertDormBinding(ctx context.Context, b *dormDB.DormBinding) error {
	s.upsertCalls.Add(1)
	return s.upsertErr
}
func (s *stubDormRepo) DeleteDormBinding(ctx context.Context, userID int) error {
	s.deleteCalls.Add(1)
	return s.deleteErr
}

var _ dormDB.DormRepoInterface = (*stubDormRepo)(nil)

// stubExtSysUserRepo 可配置的外部系统绑定仓储替身（仅登记用到的两个方法，其余零值）。
type stubExtSysUserRepo struct {
	sysUser     *extSysUserDB.SysUser
	getErr      error
	upsertErr   error
	upsertCalls atomic.Int64
}

func (s *stubExtSysUserRepo) GetSysUserByUserID(ctx context.Context, userID, sysCode string) (*extSysUserDB.SysUser, error) {
	return s.sysUser, s.getErr
}
func (s *stubExtSysUserRepo) DeleteSysUser(ctx context.Context, userID, sysCode string) error {
	return nil
}
func (s *stubExtSysUserRepo) ListSysUsersByUserID(ctx context.Context, userID string) ([]extSysUserDB.SysUser, error) {
	return nil, nil
}
func (s *stubExtSysUserRepo) UpsertSysUser(ctx context.Context, userID, sysCode, username, password string) error {
	s.upsertCalls.Add(1)
	return s.upsertErr
}
func (s *stubExtSysUserRepo) GetSysUserByUsername(ctx context.Context, username, sysCode string) (*extSysUserDB.SysUser, error) {
	return nil, nil
}
func (s *stubExtSysUserRepo) UpdateVpnEnabled(ctx context.Context, userID, sysCode string, enabled *bool) error {
	return nil
}

var _ extSysUserDB.ExtUserRepoInterface = (*stubExtSysUserRepo)(nil)

// stubSysCredRepo 可配置的子系统凭证缓存仓储替身。
type stubSysCredRepo struct {
	getFunc  func(ctx context.Context, userID, sysCode string) (*extSysUserCache.SysCredential, error)
	setErr   error
	setCalls atomic.Int64
}

func (s *stubSysCredRepo) Get(ctx context.Context, userID, sysCode string) (*extSysUserCache.SysCredential, error) {
	if s.getFunc != nil {
		return s.getFunc(ctx, userID, sysCode)
	}
	return nil, nil
}
func (s *stubSysCredRepo) All(ctx context.Context, userID string) (extSysUserCache.SysCredentials, error) {
	return extSysUserCache.SysCredentials{}, nil
}
func (s *stubSysCredRepo) Set(ctx context.Context, userID, sysCode, token string) error {
	s.setCalls.Add(1)
	return s.setErr
}
func (s *stubSysCredRepo) Delete(ctx context.Context, userID, sysCode string) error { return nil }
func (s *stubSysCredRepo) SetElectricityCredential(ctx context.Context, cookies map[string]string) error {
	return nil
}

var _ extSysUserCache.SysCredentialRepoInterface = (*stubSysCredRepo)(nil)

// newTestService 构造被测 Service 及替身。
func newTestService(t *testing.T) (*Service, *stubDormGateway, *stubRecorder, *stubDormRepo, *stubExtSysUserRepo, *stubSysCredRepo) {
	t.Helper()
	gateway := &stubDormGateway{}
	recorder := &stubRecorder{}
	dormRepo := &stubDormRepo{}
	extRepo := &stubExtSysUserRepo{}
	sysCred := &stubSysCredRepo{}
	svc := NewService(&config.Config{Dorm: config.DormConfig{TaskID: "task-1"}}, gateway, recorder, dormRepo, credential.NewResolver(extRepo), sysCred)
	return svc, gateway, recorder, dormRepo, extRepo, sysCred
}

// ---------- 基础信息 ----------

// TestGetBuildings 有效校区返回楼栋列表，无效校区返回空。
func TestGetBuildings(t *testing.T) {
	svc, _, _, _, _, _ := newTestService(t)
	items := svc.GetBuildings("NewS")
	require.NotEmpty(t, items)
	assert.Equal(t, "01", items[0].LdID)
	assert.Empty(t, svc.GetBuildings("Unknown"))
}

// ---------- 绑定 ----------

// TestBindDormSuccess 绑定成功：记录成功登录、保存绑定与凭证。
func TestBindDormSuccess(t *testing.T) {
	svc, gateway, recorder, _, extRepo, sysCred := newTestService(t)
	gateway.loginResp = &dormDomain.DormLoginResponse{RefreshToken: "refresh-tok", Username: "stu1", NickName: "nick"}

	resp, appErr := svc.BindDorm(context.Background(), "u1", "2021001", "pwd123")
	require.Nil(t, appErr)
	require.NotNil(t, resp)
	assert.Equal(t, "dorm", resp.SysCode)
	assert.Equal(t, "stu1", resp.Username)
	assert.Equal(t, "nick", resp.NickName)
	assert.Greater(t, resp.BindTime, int64(0))

	log := recorder.lastLogin()
	require.NotNil(t, log)
	assert.Equal(t, 1, log.Success)
	assert.Equal(t, oplog.LoginTypeDorm, log.LoginType)
	// 密码不再落库（凭证由前端设备持有），extRepo 不再被调用
	assert.Equal(t, int64(0), extRepo.upsertCalls.Load())
	assert.Equal(t, int64(1), sysCred.setCalls.Load())
}

// TestBindDormLoginFail 登录失败：记录失败登录并返回绑定错误。
func TestBindDormLoginFail(t *testing.T) {
	svc, gateway, recorder, _, _, _ := newTestService(t)
	gateway.loginErr = errors.New("invalid credentials")

	resp, appErr := svc.BindDorm(context.Background(), "u1", "2021001", "bad")
	require.Nil(t, resp)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeBindFailed, appErr.Code)

	log := recorder.lastLogin()
	require.NotNil(t, log)
	assert.Equal(t, 0, log.Success)
	assert.Equal(t, "invalid credentials", log.FailReason)
}

// TestBindDormSaveCredFail 密码不再落库，即使 extRepo 有错误也不影响绑定。
func TestBindDormSaveCredFail(t *testing.T) {
	svc, gateway, _, _, extRepo, _ := newTestService(t)
	gateway.loginResp = &dormDomain.DormLoginResponse{RefreshToken: "t", Username: "u", NickName: "n"}
	extRepo.upsertErr = errors.New("db down")

	resp, appErr := svc.BindDorm(context.Background(), "u1", "2021001", "pwd123")
	require.Nil(t, appErr)
	require.NotNil(t, resp)
	assert.Equal(t, "dorm", resp.SysCode)
}

// TestBindDormRoomSuccess 绑定宿舍成功。
func TestBindDormRoomSuccess(t *testing.T) {
	svc, _, _, dormRepo, _, _ := newTestService(t)
	req := &DormBindingRequest{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}

	resp, appErr := svc.BindDormRoom(context.Background(), 1, req)
	require.Nil(t, appErr)
	require.NotNil(t, resp)
	assert.Equal(t, "NewS", resp.Xiaoqu)
	assert.Equal(t, "10", resp.LdID)
	assert.Equal(t, "301", resp.RoomNo)
	assert.Equal(t, int64(1), dormRepo.upsertCalls.Load())
}

// TestBindDormRoomInvalidRoomNo 房间号非 3 位时拒绝且不落库。
func TestBindDormRoomInvalidRoomNo(t *testing.T) {
	svc, _, _, dormRepo, _, _ := newTestService(t)
	req := &DormBindingRequest{Xiaoqu: "NewS", LdID: "10", RoomNo: "30"}

	resp, appErr := svc.BindDormRoom(context.Background(), 1, req)
	require.Nil(t, resp)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeInvalidParam, appErr.Code)
	assert.Equal(t, int64(0), dormRepo.upsertCalls.Load())
}

// TestBindDormRoomRepoError 落库失败返回 DB 错误。
func TestBindDormRoomRepoError(t *testing.T) {
	svc, _, _, dormRepo, _, _ := newTestService(t)
	dormRepo.upsertErr = errors.New("db down")
	req := &DormBindingRequest{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}

	resp, appErr := svc.BindDormRoom(context.Background(), 1, req)
	require.Nil(t, resp)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeDBError, appErr.Code)
}

// TestGetDormBindingSuccess 获取宿舍绑定成功。
func TestGetDormBindingSuccess(t *testing.T) {
	svc, _, _, dormRepo, _, _ := newTestService(t)
	dormRepo.binding = &dormDB.DormBinding{Xiaoqu: "NewS", LdID: "10", RoomNo: "301"}

	resp, appErr := svc.GetDormBinding(context.Background(), 1)
	require.Nil(t, appErr)
	require.NotNil(t, resp)
	assert.Equal(t, "NewS", resp.Xiaoqu)
	assert.Equal(t, "301", resp.RoomNo)
}

// TestGetDormBindingNotBound 未绑定时返回未绑定错误。
func TestGetDormBindingNotBound(t *testing.T) {
	svc, _, _, dormRepo, _, _ := newTestService(t)
	dormRepo.getErr = dbutil.ErrNotFound

	resp, appErr := svc.GetDormBinding(context.Background(), 1)
	require.Nil(t, resp)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeNotBound, appErr.Code)
}

// TestDeleteDormBindingService 删除绑定成功。
func TestDeleteDormBindingService(t *testing.T) {
	svc, _, _, dormRepo, _, _ := newTestService(t)
	appErr := svc.DeleteDormBindingService(context.Background(), 1)
	require.Nil(t, appErr)
	assert.Equal(t, int64(1), dormRepo.deleteCalls.Load())
}

// TestDeleteDormBindingServiceError 删除失败返回 DB 错误。
func TestDeleteDormBindingServiceError(t *testing.T) {
	svc, _, _, dormRepo, _, _ := newTestService(t)
	dormRepo.deleteErr = errors.New("db down")
	appErr := svc.DeleteDormBindingService(context.Background(), 1)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeDBError, appErr.Code)
}

// ---------- 晚寝任务与签到 ----------

// TestGetDormTaskInfoSuccess 查询任务信息：无缓存凭证时登录后查询。
func TestGetDormTaskInfoSuccess(t *testing.T) {
	svc, gateway, _, _, extRepo, sysCred := newTestService(t)
	extRepo.sysUser = &extSysUserDB.SysUser{Username: "stu1", Password: encryptPwd(t, "pwd123")}
	gateway.loginResp = &dormDomain.DormLoginResponse{RefreshToken: "rt"}
	gateway.doFunc = func(ctx context.Context, token, method, path string, params map[string]string, body any, result any) (int, error) {
		if r, ok := result.(*dormTaskResponse); ok {
			r.Data.DormitoryRegisterVO = DormTaskInfo{RoomID: "room1", LocationLat: "31.0", LocationLng: "118.0"}
		}
		return 200, nil
	}

	info, appErr := svc.GetDormTaskInfo(credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{"dorm": {Account: "u", Password: "pwd123"}}), "u1")
	require.Nil(t, appErr)
	require.NotNil(t, info)
	assert.Equal(t, "room1", info.RoomID)
	assert.Equal(t, int64(1), gateway.loginCalls.Load())
	assert.Equal(t, int64(1), sysCred.setCalls.Load())
}

// TestGetDormTaskInfoNotBound 未绑定晚寝系统时返回未绑定错误。
func TestGetDormTaskInfoNotBound(t *testing.T) {
	svc, _, _, _, extRepo, _ := newTestService(t)
	extRepo.getErr = dbutil.ErrNotFound

	// 不注入凭证 → 无 context 无 DB → NOT_BOUND
	info, appErr := svc.GetDormTaskInfo(context.Background(), "u1")
	require.Nil(t, info)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeNotBound, appErr.Code)
}

// TestGetDormTaskInfoUpstreamFail 上游查询失败返回上游错误。
func TestGetDormTaskInfoUpstreamFail(t *testing.T) {
	svc, gateway, _, _, extRepo, _ := newTestService(t)
	extRepo.sysUser = &extSysUserDB.SysUser{Username: "stu1", Password: encryptPwd(t, "pwd123")}
	gateway.loginResp = &dormDomain.DormLoginResponse{RefreshToken: "rt"}
	gateway.doFunc = func(ctx context.Context, token, method, path string, params map[string]string, body any, result any) (int, error) {
		return 0, errors.New("upstream down")
	}

	info, appErr := svc.GetDormTaskInfo(credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{"dorm": {Account: "u", Password: "pwd123"}}), "u1")
	require.Nil(t, info)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
}

// TestGetDormSignRecordsSuccess 查询签到记录：透传 taskId，返回日期与状态。
func TestGetDormSignRecordsSuccess(t *testing.T) {
	svc, gateway, _, _, extRepo, _ := newTestService(t)
	extRepo.sysUser = &extSysUserDB.SysUser{Username: "stu1", Password: encryptPwd(t, "pwd123")}
	gateway.loginResp = &dormDomain.DormLoginResponse{RefreshToken: "rt"}
	var gotParams map[string]string
	gateway.doFunc = func(ctx context.Context, token, method, path string, params map[string]string, body any, result any) (int, error) {
		assert.Equal(t, http.MethodGet, method)
		assert.Contains(t, path, "dormSignRecord/getListForApp")
		gotParams = params
		if r, ok := result.(*dormSignRecordListResponse); ok {
			r.Data.Records = []DormSignRecordItem{{SignDate: "2026-09-11", SignStatusName: "未签"}}
		}
		return 200, nil
	}

	records, appErr := svc.GetDormSignRecords(credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{"dorm": {Account: "u", Password: "pwd123"}}), "u1")
	require.Nil(t, appErr)
	require.Len(t, records, 1)
	assert.Equal(t, "task-1", gotParams["taskId"])
	assert.Equal(t, "2026-09-11", records[0].SignDate)
	assert.Equal(t, "未签", records[0].SignStatusName)
}

// TestGetDormSignStatusSuccess 查询当日签到状态：不传参（上游按登录身份解析任务与日期），仅返回状态文案。
func TestGetDormSignStatusSuccess(t *testing.T) {
	svc, gateway, _, _, extRepo, _ := newTestService(t)
	extRepo.sysUser = &extSysUserDB.SysUser{Username: "stu1", Password: encryptPwd(t, "pwd123")}
	gateway.loginResp = &dormDomain.DormLoginResponse{RefreshToken: "rt"}
	var gotParams map[string]string
	gateway.doFunc = func(ctx context.Context, token, method, path string, params map[string]string, body any, result any) (int, error) {
		assert.Contains(t, path, "dormSignRecord/getOne")
		gotParams = params
		if r, ok := result.(*dormSignStatusResponse); ok {
			r.Data.SignStatusName = "未签"
		}
		return 200, nil
	}

	status, appErr := svc.GetDormSignStatus(credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{"dorm": {Account: "u", Password: "pwd123"}}), "u1")
	require.Nil(t, appErr)
	require.NotNil(t, status)
	assert.Equal(t, "未签", status.SignStatusName)
	assert.Nil(t, gotParams)
}

// TestGetDormSignStatusUpstreamFail 上游查询失败返回上游错误。
func TestGetDormSignStatusUpstreamFail(t *testing.T) {
	svc, gateway, _, _, extRepo, _ := newTestService(t)
	extRepo.sysUser = &extSysUserDB.SysUser{Username: "stu1", Password: encryptPwd(t, "pwd123")}
	gateway.loginResp = &dormDomain.DormLoginResponse{RefreshToken: "rt"}
	gateway.doFunc = func(ctx context.Context, token, method, path string, params map[string]string, body any, result any) (int, error) {
		return 0, errors.New("upstream down")
	}

	status, appErr := svc.GetDormSignStatus(credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{"dorm": {Account: "u", Password: "pwd123"}}), "u1")
	require.Nil(t, status)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
}

// TestGetDormSignRecordsUpstreamFail 上游查询失败返回上游错误。
func TestGetDormSignRecordsUpstreamFail(t *testing.T) {
	svc, gateway, _, _, extRepo, _ := newTestService(t)
	extRepo.sysUser = &extSysUserDB.SysUser{Username: "stu1", Password: encryptPwd(t, "pwd123")}
	gateway.loginResp = &dormDomain.DormLoginResponse{RefreshToken: "rt"}
	gateway.doFunc = func(ctx context.Context, token, method, path string, params map[string]string, body any, result any) (int, error) {
		return 0, errors.New("upstream down")
	}

	records, appErr := svc.GetDormSignRecords(credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{"dorm": {Account: "u", Password: "pwd123"}}), "u1")
	require.Nil(t, records)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
}

// TestDoDormSignSuccess 完整签到流程：任务信息 → API 日志 → 微信配置 → 签到，四次请求各登录一次。
func TestDoDormSignSuccess(t *testing.T) {
	svc, gateway, _, _, extRepo, sysCred := newTestService(t)
	extRepo.sysUser = &extSysUserDB.SysUser{Username: "stu1", Password: encryptPwd(t, "pwd123")}
	gateway.loginResp = &dormDomain.DormLoginResponse{RefreshToken: "rt"}
	gateway.doFunc = func(ctx context.Context, token, method, path string, params map[string]string, body any, result any) (int, error) {
		switch r := result.(type) {
		case *dormTaskResponse:
			r.Data.DormitoryRegisterVO = DormTaskInfo{RoomID: "room1", LocationLat: "31.0", LocationLng: "118.0"}
		case *dormSignResponse:
			r.Code = 0
			r.Success = true
			r.Msg = "ok"
		}
		return 200, nil
	}

	result, appErr := svc.DoDormSign(credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{"dorm": {Account: "u", Password: "pwd123"}}), "u1")
	require.Nil(t, appErr)
	require.NotNil(t, result)
	assert.True(t, result.Success)
	assert.Equal(t, 0, result.Code)
	// 无缓存凭证：任务/日志/微信配置/签到四个子请求各自触发一次登录与写缓存
	assert.Equal(t, int64(4), gateway.loginCalls.Load())
	assert.Equal(t, int64(4), sysCred.setCalls.Load())
}

// TestDoDormSignApiLogFail API 日志失败不阻断签到。
func TestDoDormSignApiLogFail(t *testing.T) {
	svc, gateway, _, _, extRepo, _ := newTestService(t)
	extRepo.sysUser = &extSysUserDB.SysUser{Username: "stu1", Password: encryptPwd(t, "pwd123")}
	gateway.loginResp = &dormDomain.DormLoginResponse{RefreshToken: "rt"}
	gateway.doFunc = func(ctx context.Context, token, method, path string, params map[string]string, body any, result any) (int, error) {
		if result == nil { // sendDormAPILog 无 result，路径为 API 日志
			return 0, errors.New("api log fail")
		}
		switch r := result.(type) {
		case *dormTaskResponse:
			r.Data.DormitoryRegisterVO = DormTaskInfo{RoomID: "room1", LocationLat: "31.0", LocationLng: "118.0"}
		case *dormSignResponse:
			r.Success = true
		}
		return 200, nil
	}

	result, appErr := svc.DoDormSign(credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{"dorm": {Account: "u", Password: "pwd123"}}), "u1")
	require.Nil(t, appErr)
	require.NotNil(t, result)
	assert.True(t, result.Success)
}

// TestDoDormSignWechatConfigFail 微信配置失败时中止签到。
func TestDoDormSignWechatConfigFail(t *testing.T) {
	svc, gateway, _, _, extRepo, _ := newTestService(t)
	extRepo.sysUser = &extSysUserDB.SysUser{Username: "stu1", Password: encryptPwd(t, "pwd123")}
	gateway.loginResp = &dormDomain.DormLoginResponse{RefreshToken: "rt"}
	gateway.doFunc = func(ctx context.Context, token, method, path string, params map[string]string, body any, result any) (int, error) {
		if _, ok := result.(*dormWechatConfigResponse); ok {
			return 0, errors.New("upstream down")
		}
		if r, ok := result.(*dormTaskResponse); ok {
			r.Data.DormitoryRegisterVO = DormTaskInfo{RoomID: "room1", LocationLat: "31.0", LocationLng: "118.0"}
		}
		return 200, nil
	}

	result, appErr := svc.DoDormSign(credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{"dorm": {Account: "u", Password: "pwd123"}}), "u1")
	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
}

// TestDoDormSignSignFail 签到 mutation dispatch 后失败返回 effect-unknown。
func TestDoDormSignSignFail(t *testing.T) {
	svc, gateway, _, _, extRepo, _ := newTestService(t)
	extRepo.sysUser = &extSysUserDB.SysUser{Username: "stu1", Password: encryptPwd(t, "pwd123")}
	gateway.loginResp = &dormDomain.DormLoginResponse{RefreshToken: "rt"}
	gateway.doFunc = func(ctx context.Context, token, method, path string, params map[string]string, body any, result any) (int, error) {
		if _, ok := result.(*dormSignResponse); ok {
			return 0, errors.New("sign upstream down")
		}
		if r, ok := result.(*dormTaskResponse); ok {
			r.Data.DormitoryRegisterVO = DormTaskInfo{RoomID: "room1", LocationLat: "31.0", LocationLng: "118.0"}
		}
		return 200, nil
	}

	result, appErr := svc.DoDormSign(credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{"dorm": {Account: "u", Password: "pwd123"}}), "u1")
	require.Nil(t, result)
	require.NotNil(t, appErr)
	assert.Contains(t, appErr.Message, "勿直接重复提交")
	assert.Equal(t, apperror.ErrCodeUpstreamEffectUnknown, appErr.Code)
}

func TestDormMutation401ThenReloginFailureIsNotEffectUnknown(t *testing.T) {
	svc, gateway, _, _, extRepo, sysCred := newTestService(t)
	extRepo.sysUser = &extSysUserDB.SysUser{Username: "stu1", Password: encryptPwd(t, "pwd123")}
	sysCred.getFunc = func(context.Context, string, string) (*extSysUserCache.SysCredential, error) {
		return &extSysUserCache.SysCredential{Token: `{"refresh_token":"cached"}`}, nil
	}
	gateway.doFunc = func(context.Context, string, string, string, map[string]string, any, any) (int, error) {
		return 401, nil
	}
	gateway.loginErr = errors.New("relogin unavailable")

	err := svc.dormRequestWithOutcome(credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{"dorm": {Account: "stu1", Password: "pwd123"}}), "u1", "POST", DormSignURL, nil, struct{}{}, &dormSignResponse{}, true)

	require.Error(t, err)
	assert.False(t, operationoutcome.IsEffectUnknown(err), "401 proves first dispatch rejected; relogin fails before second dispatch")
	assert.Equal(t, int64(1), gateway.doCalls.Load())
}

// ---------- Token 管理与重试 ----------

// TestDormRequest401Retry 缓存 token 生效；401 时重新登录并使用新 token 重试一次。
func TestDormRequest401Retry(t *testing.T) {
	svc, gateway, _, _, extRepo, sysCred := newTestService(t)
	extRepo.sysUser = &extSysUserDB.SysUser{Username: "stu1", Password: encryptPwd(t, "pwd123")}
	sysCred.getFunc = func(ctx context.Context, userID, sysCode string) (*extSysUserCache.SysCredential, error) {
		return &extSysUserCache.SysCredential{Token: `{"refresh_token":"cached"}`}, nil
	}
	gateway.loginResp = &dormDomain.DormLoginResponse{RefreshToken: "new-token"}
	first := true
	gateway.doFunc = func(ctx context.Context, token, method, path string, params map[string]string, body any, result any) (int, error) {
		if first {
			first = false
			assert.Equal(t, "cached", token)
			return 401, nil
		}
		assert.Equal(t, "new-token", token)
		return 200, nil
	}

	err := svc.dormRequest(credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{"dorm": {Account: "stu1", Password: "pwd123"}}), "u1", "GET", "/path", nil, nil)
	require.NoError(t, err)
	assert.Equal(t, int64(1), gateway.loginCalls.Load())
	assert.Equal(t, int64(2), gateway.doCalls.Load())
	assert.Equal(t, int64(1), sysCred.setCalls.Load())
}

// TestEnsureDormTokenLoginFail 无缓存凭证且登录失败时返回绑定错误。
func TestEnsureDormTokenLoginFail(t *testing.T) {
	svc, gateway, _, _, extRepo, _ := newTestService(t)
	extRepo.sysUser = &extSysUserDB.SysUser{Username: "stu1", Password: encryptPwd(t, "pwd123")}
	gateway.loginErr = errors.New("bad creds")

	token, err := svc.ensureDormToken(credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{"dorm": {Account: "u", Password: "pwd123"}}), "u1", false)
	require.Empty(t, token)
	require.Error(t, err)
	var appErr *apperror.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, apperror.ErrCodeBindFailed, appErr.Code)
}

// TestDormRequestTokenSetFail 写凭证缓存失败不影响请求（凭证仍从登录获取）。
// CredentialManager 设计为缓存写入失败不阻塞请求，与 jwxt/chaoxing/electricity 一致。
func TestDormRequestTokenSetFail(t *testing.T) {
	svc, gateway, _, _, extRepo, sysCred := newTestService(t)
	extRepo.sysUser = &extSysUserDB.SysUser{Username: "stu1", Password: encryptPwd(t, "pwd123")}
	gateway.loginResp = &dormDomain.DormLoginResponse{RefreshToken: "rt"}
	gateway.doFunc = func(ctx context.Context, token, method, path string, params map[string]string, body any, result any) (int, error) {
		return 200, nil
	}
	sysCred.setErr = errors.New("redis down")

	err := svc.dormRequest(credential.WithSystemCredsMap(context.Background(), credential.SystemCredsMap{"dorm": {Account: "stu1", Password: "pwd123"}}), "u1", "GET", "/path", nil, nil)
	require.NoError(t, err)
	assert.Equal(t, int64(1), gateway.doCalls.Load())
}

// TestGetTsMD5 校验签到验证码为标准 32 位十六进制 MD5。
func TestGetTsMD5(t *testing.T) {
	hash := GetTsMD5()
	require.Len(t, hash, 32)
	_, err := hex.DecodeString(hash)
	require.NoError(t, err)
}

// TestGetDormTaskInfoCachedTokenDoesNotOutliveBinding 回归：解绑后旧 token 缓存不能继续授权新请求。
func TestGetDormTaskInfoCachedTokenDoesNotOutliveBinding(t *testing.T) {
	svc, gateway, _, _, extRepo, sysCred := newTestService(t)
	extRepo.getErr = dbutil.ErrNotFound
	sysCred.getFunc = func(ctx context.Context, userID, sysCode string) (*extSysUserCache.SysCredential, error) {
		return &extSysUserCache.SysCredential{Token: `{"refresh_token":"cached"}`}, nil
	}

	// 不注入凭证 → 绑定已删除，旧 token 不应被使用
	info, appErr := svc.GetDormTaskInfo(context.Background(), "u1")
	require.Nil(t, info)
	require.NotNil(t, appErr)
	assert.Equal(t, apperror.ErrCodeNotBound, appErr.Code)
	assert.Zero(t, gateway.doCalls.Load(), "绑定已删除时不应使用旧 token 请求上游")
}
