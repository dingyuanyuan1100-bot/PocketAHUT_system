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

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/schedule/application"
	"github.com/domye/campus/pkg/jwt"
	"github.com/domye/campus/pkg/response"
	userDB "github.com/domye/campus/storage/database/user"
	"github.com/gin-gonic/gin"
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

// TestMain 初始化配置：Auth/APIRateLimit 中间件依赖 config.GetConfig()。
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

// schedule Handler 的 transport status 必须与响应体 code 一致；scheduleDecode 会统一验证该不变量。

// ---------- 依赖替身 ----------

// stubUserRepo 用户仓储替身：仅 GetUserByID 影响 HasBoundEmail 判定。
type stubUserRepo struct {
	email *string
	err   error
}

func (s *stubUserRepo) GetUserByID(_ context.Context, _ string) (*userDB.User, error) {
	if s.err != nil {
		return nil, s.err
	}
	return &userDB.User{Email: s.email}, nil
}
func (s *stubUserRepo) CreateUser(_ context.Context, _ *userDB.User) error { return nil }
func (s *stubUserRepo) GetUserByUsername(_ context.Context, _ string) (*userDB.User, error) {
	return nil, nil
}
func (s *stubUserRepo) GetUsersByIDs(_ context.Context, _ []int) (map[int]*userDB.User, error) {
	return nil, nil
}
func (s *stubUserRepo) GetUserByEmail(_ context.Context, _ string) (*userDB.User, error) {
	return nil, nil
}
func (s *stubUserRepo) GetUserByWeChatID(_ context.Context, _ string) (*userDB.User, error) {
	return nil, nil
}
func (s *stubUserRepo) UpdateLastLoginTime(_ context.Context, _ int, _ int64) error { return nil }
func (s *stubUserRepo) UpdateUserWeChatID(_ context.Context, _ int, _ *string) error {
	return nil
}
func (s *stubUserRepo) UpdateUserProfile(_ context.Context, _ int, _ map[string]any) error {
	return nil
}
func (s *stubUserRepo) UpdateUserPassword(_ context.Context, _ int, _ string) error { return nil }
func (s *stubUserRepo) UpdateUserEmail(_ context.Context, _ int, _ *string) error   { return nil }

// stubTaskCfgRepo 通用任务配置仓储替身。
type stubTaskCfgRepo struct {
	list      []userDB.UserTaskConfig
	listErr   error
	cfg       *userDB.UserTaskConfig
	cfgErr    error
	cfgID     int
	cfgIDErr  error
	deleteErr error
}

func (s *stubTaskCfgRepo) GetTaskConfigsByUserID(_ context.Context, _ int) ([]userDB.UserTaskConfig, error) {
	return s.list, s.listErr
}
func (s *stubTaskCfgRepo) GetTaskConfig(_ context.Context, _ int, _ string) (*userDB.UserTaskConfig, error) {
	return s.cfg, s.cfgErr
}
func (s *stubTaskCfgRepo) GetTaskConfigID(_ context.Context, _ int, _ string) (int, error) {
	return s.cfgID, s.cfgIDErr
}
func (s *stubTaskCfgRepo) DeleteTaskConfig(_ context.Context, _ int, _ string) error {
	return s.deleteErr
}
func (s *stubTaskCfgRepo) DisableTaskConfig(_ context.Context, _ int) error { return nil }
func (s *stubTaskCfgRepo) ListEnabledTaskSchedules(_ context.Context) ([]userDB.UserTaskSchedule, error) {
	return nil, nil
}
func (s *stubTaskCfgRepo) GetTaskScheduleByID(_ context.Context, _ int) (*userDB.UserTaskSchedule, error) {
	return nil, nil
}
func (s *stubTaskCfgRepo) EnsureTaskRuntimes(_ context.Context, _ []userDB.TaskRuntimeSeed) error {
	return nil
}
func (s *stubTaskCfgRepo) UpdateTaskRuntimeNextRunAt(_ context.Context, _ int, _ int64) error {
	return nil
}
func (s *stubTaskCfgRepo) UpdateTaskRuntimeAfterRun(_ context.Context, _ userDB.TaskRuntimeUpdate) error {
	return nil
}

// stubElecRepo 电费任务配置仓储替身。
type stubElecRepo struct {
	detail *userDB.UserElectricityTaskConfig
	getErr error
	err    error
}

func (s *stubElecRepo) GetElectricityTaskConfig(_ context.Context, _ int) (*userDB.UserElectricityTaskConfig, error) {
	return s.detail, s.getErr
}

func (s *stubElecRepo) UpsertElectricityTask(_ context.Context, _ userDB.UserElectricityTaskUpdate) error {
	return s.err
}

// stubGradeRepo 成绩任务配置仓储替身。
type stubGradeRepo struct{ err error }

func (s *stubGradeRepo) UpsertGradeTask(_ context.Context, _ userDB.UserGradeTaskUpdate) error {
	return s.err
}

// ---------- 构造与请求辅助 ----------

// newScheduleHandler 构造 Handler。队列用 noop 替身：本包只覆盖 TaskConfigService 分支。
func newScheduleHandler(userRepo *stubUserRepo, taskRepo *stubTaskCfgRepo, elecRepo *stubElecRepo, gradeRepo *stubGradeRepo) *Handler {
	if userRepo == nil {
		userRepo = &stubUserRepo{}
	}
	if taskRepo == nil {
		taskRepo = &stubTaskCfgRepo{}
	}
	if elecRepo == nil {
		elecRepo = &stubElecRepo{}
	}
	if gradeRepo == nil {
		gradeRepo = &stubGradeRepo{}
	}
	svc := application.NewTaskConfigService(application.TaskConfigDeps{
		UserRepo:           userRepo,
		UserTaskConfigRepo: taskRepo,
		UserElecTaskRepo:   elecRepo,
		UserGradeTaskRepo:  gradeRepo,
		Queue:              application.NewNoopTaskQueue(),
	})
	return NewHandler(svc)
}

func newScheduleRouter(h *Handler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	RegisterRoutes(h)(r)
	return r
}

// scheduleToken 生成指定 userID 的合法 JWT。
func scheduleToken(t *testing.T, userID string) string {
	t.Helper()
	token, err := jwt.GenerateToken(userID, "alice", "unit-test-jwt-secret")
	require.NoError(t, err)
	return token
}

func scheduleRequest(t *testing.T, r *gin.Engine, method, path string, body []byte, userID string) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Authorization", "Bearer "+scheduleToken(t, userID))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func scheduleDecode(t *testing.T, w *httptest.ResponseRecorder) response.Response {
	t.Helper()
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, resp.Code, w.Code, "HTTP status must match response body code")
	return resp
}

// 电费/成绩任务的合法请求体。
var (
	electricityBody = []byte(`{"enabled":true,"window_start_minute":480,"window_end_minute":1320,"check_interval_minutes":30}`)
	gradeBody       = []byte(`{"enabled":true,"window_start_minute":480,"window_end_minute":1320,"check_interval_minutes":30}`)
)

func TestScheduleRegisterRoutes(t *testing.T) {
	r := newScheduleRouter(newScheduleHandler(nil, nil, nil, nil))
	require.Len(t, r.Routes(), 4)

	var paths []string
	for _, rt := range r.Routes() {
		paths = append(paths, rt.Method+" "+rt.Path)
	}
	require.Contains(t, paths, "GET /user/tasks")
	require.Contains(t, paths, "PUT /user/tasks/electricity")
	require.Contains(t, paths, "PUT /user/tasks/grade")
	require.Contains(t, paths, "DELETE /user/tasks/:taskType")
}

func TestScheduleListTasks(t *testing.T) {
	t.Run("成功返回任务列表并保留电费阈值", func(t *testing.T) {
		air := 12.5
		room := 20.0
		taskRepo := &stubTaskCfgRepo{list: []userDB.UserTaskConfig{{ID: 7, TaskType: userDB.TaskTypeElectricity, Enabled: true}}}
		elecRepo := &stubElecRepo{detail: &userDB.UserElectricityTaskConfig{TaskConfigID: 7, AirRemindThreshold: &air, RoomRemindThreshold: &room}}
		w := scheduleRequest(t, newScheduleRouter(newScheduleHandler(nil, taskRepo, elecRepo, nil)), http.MethodGet, "/user/tasks", nil, "42")
		resp := scheduleDecode(t, w)
		require.Equal(t, 200, resp.Code)
		raw, err := json.Marshal(resp.Data)
		require.NoError(t, err)
		require.Contains(t, string(raw), `"air_remind_threshold":12.5`)
		require.Contains(t, string(raw), `"room_remind_threshold":20`)
	})

	t.Run("用户ID格式错误返回 400", func(t *testing.T) {
		w := scheduleRequest(t, newScheduleRouter(newScheduleHandler(nil, nil, nil, nil)), http.MethodGet, "/user/tasks", nil, "abc")
		resp := scheduleDecode(t, w)
		require.Equal(t, 400, resp.Code)
		require.Equal(t, "INVALID_USER_ID", resp.ErrorCode)
	})

	t.Run("DB 故障返回 500", func(t *testing.T) {
		taskRepo := &stubTaskCfgRepo{listErr: errors.New("db down")}
		w := scheduleRequest(t, newScheduleRouter(newScheduleHandler(nil, taskRepo, nil, nil)), http.MethodGet, "/user/tasks", nil, "42")
		resp := scheduleDecode(t, w)
		require.Equal(t, 500, resp.Code)
		require.Equal(t, "INTERNAL_ERROR", resp.ErrorCode)
	})
}

func TestScheduleUpsertElectricityTask(t *testing.T) {
	t.Run("用户ID格式错误返回 400", func(t *testing.T) {
		w := scheduleRequest(t, newScheduleRouter(newScheduleHandler(nil, nil, nil, nil)), http.MethodPut, "/user/tasks/electricity", electricityBody, "abc")
		resp := scheduleDecode(t, w)
		require.Equal(t, 400, resp.Code)
	})

	t.Run("非法 JSON 返回 400", func(t *testing.T) {
		w := scheduleRequest(t, newScheduleRouter(newScheduleHandler(nil, nil, nil, nil)), http.MethodPut, "/user/tasks/electricity", []byte("{bad"), "42")
		resp := scheduleDecode(t, w)
		require.Equal(t, 400, resp.Code)
		require.Equal(t, "INVALID_PARAM", resp.ErrorCode)
	})

	t.Run("启用但未绑定邮箱返回 400", func(t *testing.T) {
		_ = &stubUserRepo{email: nil} // 未绑定
		w := scheduleRequest(t, newScheduleRouter(newScheduleHandler(&stubUserRepo{}, nil, nil, nil)), http.MethodPut, "/user/tasks/electricity", electricityBody, "42")
		resp := scheduleDecode(t, w)
		require.Equal(t, 400, resp.Code)
		require.Equal(t, "请先绑定邮箱", resp.Message)
	})

	t.Run("启用且已绑定邮箱保存成功", func(t *testing.T) {
		email := "a@b.com"
		_ = &stubUserRepo{email: &email}
		w := scheduleRequest(t, newScheduleRouter(newScheduleHandler(&stubUserRepo{}, nil, &stubElecRepo{}, nil)), http.MethodPut, "/user/tasks/electricity", electricityBody, "42")
		resp := scheduleDecode(t, w)
		require.Equal(t, 200, resp.Code)
	})

	t.Run("午夜 00:00 作为显式开始时间合法", func(t *testing.T) {
		email := "a@b.com"
		body := []byte(`{"enabled":true,"window_start_minute":0,"window_end_minute":60,"check_interval_minutes":30}`)
		w := scheduleRequest(t, newScheduleRouter(newScheduleHandler(&stubUserRepo{email: &email}, nil, &stubElecRepo{}, nil)), http.MethodPut, "/user/tasks/electricity", body, "42")
		resp := scheduleDecode(t, w)
		require.Equal(t, 200, resp.Code)
	})

	t.Run("缺少开始时间仍返回 400", func(t *testing.T) {
		email := "a@b.com"
		body := []byte(`{"enabled":true,"window_end_minute":60,"check_interval_minutes":30}`)
		w := scheduleRequest(t, newScheduleRouter(newScheduleHandler(&stubUserRepo{email: &email}, nil, &stubElecRepo{}, nil)), http.MethodPut, "/user/tasks/electricity", body, "42")
		resp := scheduleDecode(t, w)
		require.Equal(t, 400, resp.Code)
	})

	t.Run("保存失败返回 500", func(t *testing.T) {
		email := "a@b.com"
		w := scheduleRequest(t, newScheduleRouter(newScheduleHandler(&stubUserRepo{email: &email}, nil, &stubElecRepo{err: errors.New("db down")}, nil)), http.MethodPut, "/user/tasks/electricity", electricityBody, "42")
		resp := scheduleDecode(t, w)
		require.Equal(t, 500, resp.Code)
		require.Equal(t, "INTERNAL_ERROR", resp.ErrorCode)
	})
}

func TestScheduleUpsertGradeTask(t *testing.T) {
	t.Run("启用但未绑定邮箱返回 400", func(t *testing.T) {
		_ = &stubUserRepo{email: nil}
		w := scheduleRequest(t, newScheduleRouter(newScheduleHandler(&stubUserRepo{}, nil, nil, nil)), http.MethodPut, "/user/tasks/grade", gradeBody, "42")
		resp := scheduleDecode(t, w)
		require.Equal(t, 400, resp.Code)
		require.Equal(t, "请先绑定邮箱", resp.Message)
	})

	t.Run("启用且已绑定邮箱保存成功", func(t *testing.T) {
		email := "a@b.com"
		_ = &stubUserRepo{email: &email}
		w := scheduleRequest(t, newScheduleRouter(newScheduleHandler(&stubUserRepo{}, nil, nil, &stubGradeRepo{})), http.MethodPut, "/user/tasks/grade", gradeBody, "42")
		resp := scheduleDecode(t, w)
		require.Equal(t, 200, resp.Code)
	})

	t.Run("午夜 00:00 作为显式开始时间合法", func(t *testing.T) {
		email := "a@b.com"
		body := []byte(`{"enabled":true,"window_start_minute":0,"window_end_minute":60,"check_interval_minutes":30}`)
		w := scheduleRequest(t, newScheduleRouter(newScheduleHandler(&stubUserRepo{email: &email}, nil, nil, &stubGradeRepo{})), http.MethodPut, "/user/tasks/grade", body, "42")
		resp := scheduleDecode(t, w)
		require.Equal(t, 200, resp.Code)
	})

	t.Run("保存失败返回 500", func(t *testing.T) {
		email := "a@b.com"
		w := scheduleRequest(t, newScheduleRouter(newScheduleHandler(&stubUserRepo{email: &email}, nil, nil, &stubGradeRepo{err: errors.New("db down")})), http.MethodPut, "/user/tasks/grade", gradeBody, "42")
		resp := scheduleDecode(t, w)
		require.Equal(t, 500, resp.Code)
		require.Equal(t, "INTERNAL_ERROR", resp.ErrorCode)
	})
}

func TestScheduleDeleteTask(t *testing.T) {
	t.Run("用户ID格式错误返回 400", func(t *testing.T) {
		w := scheduleRequest(t, newScheduleRouter(newScheduleHandler(nil, nil, nil, nil)), http.MethodDelete, "/user/tasks/electricity", nil, "abc")
		resp := scheduleDecode(t, w)
		require.Equal(t, 400, resp.Code)
	})

	t.Run("无效任务类型返回 400", func(t *testing.T) {
		w := scheduleRequest(t, newScheduleRouter(newScheduleHandler(nil, nil, nil, nil)), http.MethodDelete, "/user/tasks/foo", nil, "42")
		resp := scheduleDecode(t, w)
		require.Equal(t, 400, resp.Code)
		require.Equal(t, "无效的任务类型", resp.Message)
	})

	t.Run("成功删除任务", func(t *testing.T) {
		w := scheduleRequest(t, newScheduleRouter(newScheduleHandler(nil, nil, nil, nil)), http.MethodDelete, "/user/tasks/electricity", nil, "42")
		resp := scheduleDecode(t, w)
		require.Equal(t, 200, resp.Code)
	})

	t.Run("查询配置失败返回 500", func(t *testing.T) {
		taskRepo := &stubTaskCfgRepo{cfgErr: errors.New("db down")}
		w := scheduleRequest(t, newScheduleRouter(newScheduleHandler(nil, taskRepo, nil, nil)), http.MethodDelete, "/user/tasks/electricity", nil, "42")
		resp := scheduleDecode(t, w)
		require.Equal(t, 500, resp.Code)
		require.Equal(t, "INTERNAL_ERROR", resp.ErrorCode)
	})

	t.Run("删除失败返回 500", func(t *testing.T) {
		taskRepo := &stubTaskCfgRepo{deleteErr: errors.New("db down")}
		w := scheduleRequest(t, newScheduleRouter(newScheduleHandler(nil, taskRepo, nil, nil)), http.MethodDelete, "/user/tasks/electricity", nil, "42")
		resp := scheduleDecode(t, w)
		require.Equal(t, 500, resp.Code)
		require.Equal(t, "INTERNAL_ERROR", resp.ErrorCode)
	})
}
