package application

import (
	"github.com/domye/campus/pkg/dbutil"
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/domye/campus/pkg/apperror"
	userDB "github.com/domye/campus/storage/database/user"
	"github.com/stretchr/testify/require"
)

func ptrInt(v int) *int { return &v }

type fakeUserRepo struct {
	users map[string]*userDB.User
	err   error
}

func (r *fakeUserRepo) CreateUser(ctx context.Context, user *userDB.User) error { return nil }
func (r *fakeUserRepo) GetUserByUsername(ctx context.Context, username string) (*userDB.User, error) {
	return nil, nil
}
func (r *fakeUserRepo) GetUserByID(ctx context.Context, id string) (*userDB.User, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.users[id], nil
}
func (r *fakeUserRepo) GetUsersByIDs(ctx context.Context, ids []int) (map[int]*userDB.User, error) {
	return nil, nil
}
func (r *fakeUserRepo) GetUserByEmail(ctx context.Context, email string) (*userDB.User, error) {
	return nil, nil
}
func (r *fakeUserRepo) GetUserByWeChatID(ctx context.Context, wechatID string) (*userDB.User, error) {
	return nil, nil
}
func (r *fakeUserRepo) UpdateLastLoginTime(ctx context.Context, userID int, lastLoginAt int64) error {
	return nil
}
func (r *fakeUserRepo) UpdateUserWeChatID(ctx context.Context, userID int, wechatID *string) error {
	return nil
}
func (r *fakeUserRepo) UpdateUserProfile(ctx context.Context, userID int, updates map[string]any) error {
	return nil
}
func (r *fakeUserRepo) UpdateUserPassword(ctx context.Context, userID int, hashedPassword string) error {
	return nil
}
func (r *fakeUserRepo) UpdateUserEmail(ctx context.Context, userID int, email *string) error {
	return nil
}

type fakeTaskConfigRepo struct {
	configs          []userDB.UserTaskConfig
	schedules        []userDB.UserTaskSchedule
	scheduleByID     *userDB.UserTaskSchedule
	seeds            []userDB.TaskRuntimeSeed
	nextRunTaskID    int
	nextRunAt        int64
	runtimeUpdate    userDB.TaskRuntimeUpdate
	deleteUserID     int
	deleteType       string
	disableTaskID    int
	disableCalls     int
	err              error
	listErr          error
	getScheduleErr   error
	ensureErr        error
	updateNextRunErr error
	updateRuntimeErr error
	disableErr       error
	claimResult      bool
	claimErr         error
	claimCalls       int
	claimExpected    int64
	claimNew         int64
	cfg              *userDB.UserTaskConfig
	getCfgErr        error
}

func (r *fakeTaskConfigRepo) GetTaskConfigsByUserID(ctx context.Context, userID int) ([]userDB.UserTaskConfig, error) {
	return r.configs, r.err
}
func (r *fakeTaskConfigRepo) GetTaskConfig(ctx context.Context, userID int, taskType string) (*userDB.UserTaskConfig, error) {
	return r.cfg, r.getCfgErr
}
func (r *fakeTaskConfigRepo) GetTaskConfigID(ctx context.Context, userID int, taskType string) (int, error) {
	if len(r.configs) > 0 {
		return r.configs[0].ID, r.err
	}
	return 0, r.err
}
func (r *fakeTaskConfigRepo) DeleteTaskConfig(ctx context.Context, userID int, taskType string) error {
	r.deleteUserID = userID
	r.deleteType = taskType
	return r.err
}
func (r *fakeTaskConfigRepo) DisableTaskConfig(ctx context.Context, taskConfigID int) error {
	r.disableTaskID = taskConfigID
	r.disableCalls++
	return r.disableErr
}
func (r *fakeTaskConfigRepo) ListEnabledTaskSchedules(ctx context.Context) ([]userDB.UserTaskSchedule, error) {
	return r.schedules, r.listErr
}
func (r *fakeTaskConfigRepo) GetTaskScheduleByID(ctx context.Context, taskConfigID int) (*userDB.UserTaskSchedule, error) {
	return r.scheduleByID, r.getScheduleErr
}
func (r *fakeTaskConfigRepo) EnsureTaskRuntime(ctx context.Context, taskConfigID int, nextRunAt int64) error {
	return nil
}
func (r *fakeTaskConfigRepo) EnsureTaskRuntimes(ctx context.Context, seeds []userDB.TaskRuntimeSeed) error {
	r.seeds = append([]userDB.TaskRuntimeSeed(nil), seeds...)
	return r.ensureErr
}
func (r *fakeTaskConfigRepo) UpdateTaskRuntimeNextRunAt(ctx context.Context, taskConfigID int, nextRunAt int64) error {
	r.nextRunTaskID = taskConfigID
	r.nextRunAt = nextRunAt
	return r.updateNextRunErr
}
func (r *fakeTaskConfigRepo) UpdateTaskRuntimeAfterRun(ctx context.Context, input userDB.TaskRuntimeUpdate) error {
	r.runtimeUpdate = input
	return r.updateRuntimeErr
}
func (r *fakeTaskConfigRepo) ClaimTaskRun(ctx context.Context, taskConfigID int, expectedNextRunAt, newNextRunAt int64) (bool, error) {
	r.claimCalls++
	r.claimExpected = expectedNextRunAt
	r.claimNew = newNextRunAt
	return r.claimResult, r.claimErr
}

type canceledContextRejectingTaskConfigRepo struct {
	*fakeTaskConfigRepo
}

func (r *canceledContextRejectingTaskConfigRepo) UpdateTaskRuntimeAfterRun(ctx context.Context, input userDB.TaskRuntimeUpdate) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return r.fakeTaskConfigRepo.UpdateTaskRuntimeAfterRun(ctx, input)
}

type fakeElectricityTaskRepo struct {
	last   userDB.UserElectricityTaskUpdate
	detail *userDB.UserElectricityTaskConfig
	getErr error
	err    error
}

func (r *fakeElectricityTaskRepo) GetElectricityTaskConfig(ctx context.Context, taskConfigID int) (*userDB.UserElectricityTaskConfig, error) {
	return r.detail, r.getErr
}

func (r *fakeElectricityTaskRepo) UpsertElectricityTask(ctx context.Context, input userDB.UserElectricityTaskUpdate) error {
	r.last = input
	return r.err
}

type fakeGradeTaskRepo struct {
	last userDB.UserGradeTaskUpdate
	err  error
}

func (r *fakeGradeTaskRepo) UpsertGradeTask(ctx context.Context, input userDB.UserGradeTaskUpdate) error {
	r.last = input
	return r.err
}

// fakeTaskQueue 记录调度队列刷新/移除调用，验证配置持久化与内存队列保持一致。
type fakeTaskQueue struct {
	refreshed []int
	removed   []int
	err       error
}

func (q *fakeTaskQueue) RefreshTask(ctx context.Context, taskConfigID int) error {
	if q.err != nil {
		return q.err
	}
	q.refreshed = append(q.refreshed, taskConfigID)
	return nil
}

func (q *fakeTaskQueue) RemoveTask(taskConfigID int) {
	q.removed = append(q.removed, taskConfigID)
}

func TestTaskConfigServiceHasBoundEmail(t *testing.T) {
	email := "student@example.com"
	ctx := context.Background()

	tests := []struct {
		name string
		user *userDB.User
		want bool
	}{
		{name: "bound", user: &userDB.User{Email: &email}, want: true},
		{name: "nil email", user: &userDB.User{}, want: false},
		{name: "empty email", user: &userDB.User{Email: ptrString("")}, want: false},
	}

	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeUserRepo{users: map[string]*userDB.User{strconv.Itoa(i + 1): tt.user}}
			svc := NewTaskConfigService(TaskConfigDeps{UserRepo: repo})

			got, err := svc.HasBoundEmail(ctx, i+1)

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestTaskConfigServiceHasBoundEmailPropagatesError(t *testing.T) {
	wantErr := errors.New("db down")
	svc := NewTaskConfigService(TaskConfigDeps{UserRepo: &fakeUserRepo{err: wantErr}})

	got, err := svc.HasBoundEmail(context.Background(), 1)

	require.False(t, got)
	require.ErrorIs(t, err, wantErr)
}

func TestTaskConfigServiceListTasksMapsRepositoryModels(t *testing.T) {
	air := 12.5
	room := 20.0
	repo := &fakeTaskConfigRepo{configs: []userDB.UserTaskConfig{
		{ID: 7, TaskType: userDB.TaskTypeElectricity, Enabled: true, WindowStartMinute: 480, WindowEndMinute: 720, CheckIntervalMinutes: 30},
		{ID: 8, TaskType: userDB.TaskTypeGrade, Enabled: false, WindowStartMinute: 60, WindowEndMinute: 120, CheckIntervalMinutes: 1440},
	}}
	elecRepo := &fakeElectricityTaskRepo{detail: &userDB.UserElectricityTaskConfig{
		TaskConfigID: 7, AirRemindThreshold: &air, RoomRemindThreshold: &room,
	}}
	svc := NewTaskConfigService(TaskConfigDeps{UserTaskConfigRepo: repo, UserElecTaskRepo: elecRepo})

	got, err := svc.ListTasks(context.Background(), 42)

	require.NoError(t, err)
	require.Equal(t, []TaskConfigResponse{
		{TaskType: userDB.TaskTypeElectricity, Enabled: true, WindowStartMinute: 480, WindowEndMinute: 720, CheckIntervalMinutes: 30, AirRemindThreshold: &air, RoomRemindThreshold: &room},
		{TaskType: userDB.TaskTypeGrade, Enabled: false, WindowStartMinute: 60, WindowEndMinute: 120, CheckIntervalMinutes: 1440},
	}, got.Tasks)
}

func TestTaskConfigServiceListTasksPropagatesElectricityDetailError(t *testing.T) {
	wantErr := errors.New("electricity detail down")
	repo := &fakeTaskConfigRepo{configs: []userDB.UserTaskConfig{{ID: 7, TaskType: userDB.TaskTypeElectricity}}}
	svc := NewTaskConfigService(TaskConfigDeps{UserTaskConfigRepo: repo, UserElecTaskRepo: &fakeElectricityTaskRepo{getErr: wantErr}})

	got, err := svc.ListTasks(context.Background(), 42)

	require.Nil(t, got)
	require.ErrorIs(t, err, wantErr)
}

func TestTaskConfigServiceListTasksIgnoresMissingElectricityDetail(t *testing.T) {
	repo := &fakeTaskConfigRepo{configs: []userDB.UserTaskConfig{{ID: 7, TaskType: userDB.TaskTypeElectricity, Enabled: true, WindowStartMinute: 480, WindowEndMinute: 720, CheckIntervalMinutes: 30}}}
	svc := NewTaskConfigService(TaskConfigDeps{UserTaskConfigRepo: repo, UserElecTaskRepo: &fakeElectricityTaskRepo{getErr: dbutil.ErrNotFound}})

	got, err := svc.ListTasks(context.Background(), 42)

	require.NoError(t, err)
	require.Equal(t, []TaskConfigResponse{
		{TaskType: userDB.TaskTypeElectricity, Enabled: true, WindowStartMinute: 480, WindowEndMinute: 720, CheckIntervalMinutes: 30},
	}, got.Tasks)
}

func TestTaskConfigServiceUpsertsAndDeletes(t *testing.T) {
	air := 12.5
	room := 20.0
	elecRepo := &fakeElectricityTaskRepo{}
	gradeRepo := &fakeGradeTaskRepo{}
	taskRepo := &fakeTaskConfigRepo{}
	queue := &fakeTaskQueue{}
	svc := NewTaskConfigService(TaskConfigDeps{
		UserTaskConfigRepo: taskRepo,
		UserElecTaskRepo:   elecRepo,
		UserGradeTaskRepo:  gradeRepo,
		Queue:              queue,
	})
	ctx := context.Background()

	err := svc.UpsertElectricityTask(ctx, 7, UpsertElectricityRequest{
		Enabled: true, WindowStartMinute: ptrInt(10), WindowEndMinute: 20, CheckIntervalMinutes: 5,
		AirRemindThreshold: &air, RoomRemindThreshold: &room,
	})
	require.NoError(t, err)
	require.Equal(t, userDB.UserElectricityTaskUpdate{
		UserID: 7, Enabled: true, WindowStartMinute: 10, WindowEndMinute: 20, CheckIntervalMinutes: 5,
		AirRemindThreshold: &air, RoomRemindThreshold: &room,
	}, elecRepo.last)

	err = svc.UpsertGradeTask(ctx, 8, UpsertGradeRequest{Enabled: true, WindowStartMinute: ptrInt(30), WindowEndMinute: 40, CheckIntervalMinutes: 15})
	require.NoError(t, err)
	require.Equal(t, userDB.UserGradeTaskUpdate{UserID: 8, Enabled: true, WindowStartMinute: 30, WindowEndMinute: 40, CheckIntervalMinutes: 15}, gradeRepo.last)

	err = svc.DeleteTask(ctx, 9, userDB.TaskTypeGrade)
	require.NoError(t, err)
	require.Equal(t, 9, taskRepo.deleteUserID)
	require.Equal(t, userDB.TaskTypeGrade, taskRepo.deleteType)
}

func TestTaskConfigServiceKeepsQueueInSync(t *testing.T) {
	taskRepo := &fakeTaskConfigRepo{
		configs: []userDB.UserTaskConfig{{ID: 7}},
		cfg:     &userDB.UserTaskConfig{ID: 7},
	}
	queue := &fakeTaskQueue{}
	svc := NewTaskConfigService(TaskConfigDeps{
		UserTaskConfigRepo: taskRepo,
		UserElecTaskRepo:   &fakeElectricityTaskRepo{},
		Queue:              queue,
	})
	ctx := context.Background()

	require.NoError(t, svc.UpsertElectricityTask(ctx, 7, UpsertElectricityRequest{
		Enabled: true, WindowStartMinute: ptrInt(10), WindowEndMinute: 20, CheckIntervalMinutes: 5,
	}))
	require.Equal(t, []int{7}, queue.refreshed)

	require.NoError(t, svc.DeleteTask(ctx, 7, userDB.TaskTypeGrade))
	require.Equal(t, []int{7}, queue.removed)
}

func TestTaskConfigServiceDeleteRejectsInvalidTaskType(t *testing.T) {
	queue := &fakeTaskQueue{}
	svc := NewTaskConfigService(TaskConfigDeps{UserTaskConfigRepo: &fakeTaskConfigRepo{}, Queue: queue})

	err := svc.DeleteTask(context.Background(), 1, "foo")

	require.Equal(t, apperror.ErrCodeBadRequest, apperror.AsAppError(err).Code)
	require.Empty(t, queue.removed)
}

func TestTaskConfigServicePropagatesQueueFailure(t *testing.T) {
	queue := &fakeTaskQueue{err: errors.New("queue down")}
	svc := NewTaskConfigService(TaskConfigDeps{
		UserTaskConfigRepo: &fakeTaskConfigRepo{},
		UserElecTaskRepo:   &fakeElectricityTaskRepo{},
		Queue:              queue,
	})

	err := svc.UpsertElectricityTask(context.Background(), 1, UpsertElectricityRequest{
		Enabled: true, WindowStartMinute: ptrInt(10), WindowEndMinute: 20, CheckIntervalMinutes: 5,
	})

	require.ErrorIs(t, err, queue.err)
}

func TestSchedulerExecuteTaskRejectsUnsupportedType(t *testing.T) {
	s := NewScheduler(SchedulerConfig{}, SchedulerDeps{UserTaskConfigRepo: nil})

	err := s.executeTask(context.Background(), userDB.UserTaskSchedule{TaskType: "unknown"})

	require.Error(t, err)
	require.Contains(t, err.Error(), "不支持的任务类型")
}

func TestSchedulerLoadSchedulesSeedsMissingRuntimeAndBuildsQueue(t *testing.T) {
	now := time.Now()
	repo := &fakeTaskConfigRepo{schedules: []userDB.UserTaskSchedule{
		{TaskConfigID: 1, UserID: 10, TaskType: userDB.TaskTypeElectricity, Enabled: true, WindowStartMinute: 8 * 60, WindowEndMinute: 20 * 60, CheckIntervalMinutes: 30},
		{TaskConfigID: 2, UserID: 11, TaskType: userDB.TaskTypeGrade, Enabled: true, WindowStartMinute: 8 * 60, WindowEndMinute: 20 * 60, CheckIntervalMinutes: 30, NextRunAt: now.Add(time.Hour).Unix()},
	}}
	s := NewScheduler(SchedulerConfig{}, SchedulerDeps{UserTaskConfigRepo: repo})

	err := s.loadSchedules(context.Background())

	require.NoError(t, err)
	require.Len(t, repo.seeds, 1)
	require.Equal(t, 1, repo.seeds[0].TaskConfigID)
	require.Greater(t, repo.seeds[0].NextRunAt, int64(0))
	require.Len(t, s.queue, 2)
	require.Len(t, s.tasks, 2)
	require.Equal(t, int64(1), s.versions[1])
	require.Equal(t, int64(1), s.versions[2])
}

func TestSchedulerLoadSchedulesReturnsListAndSeedErrors(t *testing.T) {
	listErr := errors.New("list failed")
	s := NewScheduler(SchedulerConfig{}, SchedulerDeps{UserTaskConfigRepo: &fakeTaskConfigRepo{listErr: listErr}})
	require.ErrorIs(t, s.loadSchedules(context.Background()), listErr)

	ensureErr := errors.New("seed failed")
	repo := &fakeTaskConfigRepo{
		schedules: []userDB.UserTaskSchedule{{TaskConfigID: 1, WindowStartMinute: 8 * 60, WindowEndMinute: 20 * 60, CheckIntervalMinutes: 30}},
		ensureErr: ensureErr,
	}
	s = NewScheduler(SchedulerConfig{}, SchedulerDeps{UserTaskConfigRepo: repo})
	require.ErrorIs(t, s.loadSchedules(context.Background()), ensureErr)
}

func TestSchedulerRefreshTaskRemovesDisabledSchedule(t *testing.T) {
	repo := &fakeTaskConfigRepo{scheduleByID: &userDB.UserTaskSchedule{TaskConfigID: 7, Enabled: false}}
	s := NewScheduler(SchedulerConfig{}, SchedulerDeps{UserTaskConfigRepo: repo})
	s.mu.Lock()
	s.pushOrReplaceLocked(&schedulerTask{schedule: userDB.UserTaskSchedule{TaskConfigID: 7}, nextRun: time.Now().Add(time.Hour), index: -1})
	s.mu.Unlock()

	err := s.RefreshTask(context.Background(), 7)

	require.NoError(t, err)
	require.Empty(t, s.queue)
	require.Nil(t, s.tasks[7])
	require.Zero(t, repo.nextRunTaskID)
}

func TestSchedulerRefreshTaskRecalculatesNextRunAndReplacesQueue(t *testing.T) {
	repo := &fakeTaskConfigRepo{scheduleByID: &userDB.UserTaskSchedule{
		TaskConfigID: 8, UserID: 20, TaskType: userDB.TaskTypeGrade, Enabled: true,
		WindowStartMinute: 0, WindowEndMinute: 24 * 60, CheckIntervalMinutes: 45,
	}}
	s := NewScheduler(SchedulerConfig{}, SchedulerDeps{UserTaskConfigRepo: repo})

	before := time.Now().Add(45 * time.Minute).Unix()
	err := s.RefreshTask(context.Background(), 8)
	after := time.Now().Add(45 * time.Minute).Unix()

	require.NoError(t, err)
	require.Equal(t, 8, repo.nextRunTaskID)
	require.GreaterOrEqual(t, repo.nextRunAt, before)
	require.LessOrEqual(t, repo.nextRunAt, after)
	require.Len(t, s.queue, 1)
	require.Equal(t, repo.nextRunAt, s.tasks[8].schedule.NextRunAt)
	require.Equal(t, int64(1), s.versions[8])
}

func TestSchedulerRefreshTaskPropagatesRepositoryErrors(t *testing.T) {
	getErr := errors.New("get failed")
	s := NewScheduler(SchedulerConfig{}, SchedulerDeps{UserTaskConfigRepo: &fakeTaskConfigRepo{getScheduleErr: getErr}})
	require.ErrorIs(t, s.RefreshTask(context.Background(), 1), getErr)

	updateErr := errors.New("update next failed")
	repo := &fakeTaskConfigRepo{
		scheduleByID:     &userDB.UserTaskSchedule{TaskConfigID: 1, Enabled: true, WindowStartMinute: 0, WindowEndMinute: 24 * 60, CheckIntervalMinutes: 10},
		updateNextRunErr: updateErr,
	}
	s = NewScheduler(SchedulerConfig{}, SchedulerDeps{UserTaskConfigRepo: repo})
	require.ErrorIs(t, s.RefreshTask(context.Background(), 1), updateErr)
}

func TestSchedulerFinishTaskUpdatesRuntimeAndRequeuesSuccess(t *testing.T) {
	repo := &fakeTaskConfigRepo{}
	s := NewScheduler(SchedulerConfig{}, SchedulerDeps{UserTaskConfigRepo: repo})
	task := &schedulerTask{schedule: userDB.UserTaskSchedule{
		TaskConfigID: 3, UserID: 30, TaskType: userDB.TaskTypeGrade,
		WindowStartMinute: 0, WindowEndMinute: 24 * 60, CheckIntervalMinutes: 15, FailCount: 2, LastError: "old",
	}, index: -1}
	s.mu.Lock()
	s.pushOrReplaceLocked(task)
	s.mu.Unlock()
	heapTask := s.popDue(time.Now().Add(time.Hour))
	require.NotNil(t, heapTask)

	s.finishTask(context.Background(), heapTask, true, nil)

	require.Equal(t, 3, repo.runtimeUpdate.TaskConfigID)
	require.True(t, repo.runtimeUpdate.Success)
	require.Empty(t, repo.runtimeUpdate.LastError)
	require.Greater(t, repo.runtimeUpdate.LastRunAt, int64(0))
	require.Equal(t, repo.runtimeUpdate.LastRunAt, repo.runtimeUpdate.LastSuccessAt)
	require.Len(t, s.queue, 1)
	require.Equal(t, 0, s.tasks[3].schedule.FailCount)
	require.Empty(t, s.tasks[3].schedule.LastError)
}

func TestSchedulerFinishTaskRecordsFailureAndTruncatesError(t *testing.T) {
	repo := &fakeTaskConfigRepo{}
	s := NewScheduler(SchedulerConfig{}, SchedulerDeps{UserTaskConfigRepo: repo})
	task := &schedulerTask{schedule: userDB.UserTaskSchedule{
		TaskConfigID: 4, UserID: 40, TaskType: userDB.TaskTypeElectricity,
		WindowStartMinute: 0, WindowEndMinute: 24 * 60, CheckIntervalMinutes: 15, FailCount: 1,
	}, index: -1}
	s.mu.Lock()
	s.pushOrReplaceLocked(task)
	s.mu.Unlock()
	heapTask := s.popDue(time.Now().Add(time.Hour))
	require.NotNil(t, heapTask)

	s.finishTask(context.Background(), heapTask, false, errors.New(strings.Repeat("错误", 400)))

	require.False(t, repo.runtimeUpdate.Success)
	require.NotEmpty(t, repo.runtimeUpdate.LastError)
	require.LessOrEqual(t, len(repo.runtimeUpdate.LastError), 512)
	require.Len(t, s.queue, 1)
	require.Equal(t, 2, s.tasks[4].schedule.FailCount)
	require.Equal(t, repo.runtimeUpdate.LastError, s.tasks[4].schedule.LastError)
}

func TestSchedulerFinishTaskAutoDisablesAfterThreshold(t *testing.T) {
	repo := &fakeTaskConfigRepo{}
	s := NewScheduler(SchedulerConfig{}, SchedulerDeps{UserTaskConfigRepo: repo})
	task := &schedulerTask{schedule: userDB.UserTaskSchedule{
		TaskConfigID: 4, UserID: 40, TaskType: userDB.TaskTypeElectricity,
		WindowStartMinute: 0, WindowEndMinute: 24 * 60, CheckIntervalMinutes: 15, FailCount: 2,
	}, index: -1}
	s.mu.Lock()
	s.pushOrReplaceLocked(task)
	s.mu.Unlock()
	heapTask := s.popDue(time.Now().Add(time.Hour))
	require.NotNil(t, heapTask)

	s.finishTask(context.Background(), heapTask, false, errors.New("boom"))

	// 达阈值(固定 3):自动禁用落库 + 移出队列,不再入队
	require.Equal(t, 1, repo.disableCalls)
	require.Equal(t, 4, repo.disableTaskID)
	require.Empty(t, s.queue)
	require.Nil(t, s.tasks[4])
}

func TestSchedulerFinishTaskBelowThresholdKeepsRetrying(t *testing.T) {
	repo := &fakeTaskConfigRepo{}
	s := NewScheduler(SchedulerConfig{}, SchedulerDeps{UserTaskConfigRepo: repo})
	task := &schedulerTask{schedule: userDB.UserTaskSchedule{
		TaskConfigID: 4, UserID: 40, TaskType: userDB.TaskTypeElectricity,
		WindowStartMinute: 0, WindowEndMinute: 24 * 60, CheckIntervalMinutes: 15, FailCount: 1,
	}, index: -1}
	s.mu.Lock()
	s.pushOrReplaceLocked(task)
	s.mu.Unlock()
	heapTask := s.popDue(time.Now().Add(time.Hour))

	s.finishTask(context.Background(), heapTask, false, errors.New("boom"))

	// 未达阈值(3):不自动禁用,继续累计 FailCount 并入队
	require.Zero(t, repo.disableCalls)
	require.Len(t, s.queue, 1)
	require.Equal(t, 2, s.tasks[4].schedule.FailCount)
}

func TestSchedulerFinishTaskUsesPlannedTimeForNextRun(t *testing.T) {
	repo := &fakeTaskConfigRepo{}
	s := NewScheduler(SchedulerConfig{}, SchedulerDeps{UserTaskConfigRepo: repo})
	// 计划 19:00 执行,但实际 21:00 才执行完(窗口外延迟)
	loc := time.FixedZone("CST", 8*3600)
	planned := time.Date(2025, 8, 1, 19, 0, 0, 0, loc)
	// 窗口 8:00-20:00,interval=1440
	task := &schedulerTask{schedule: userDB.UserTaskSchedule{
		TaskConfigID: 6, UserID: 60, TaskType: userDB.TaskTypeGrade,
		WindowStartMinute: 480, WindowEndMinute: 1200, CheckIntervalMinutes: 1440,
	}, nextRun: planned, index: -1}
	s.mu.Lock()
	s.pushOrReplaceLocked(task)
	s.mu.Unlock()
	heapTask := s.popDue(time.Now().Add(time.Hour))
	require.NotNil(t, heapTask)

	s.finishTask(context.Background(), heapTask, true, nil)

	// 基于计划时间 19:00 + 1440min → 次日 19:00,而非按实际 21:00 顺延到后天 08:00
	next := time.Unix(repo.runtimeUpdate.NextRunAt, 0)
	require.Equal(t, time.Date(2025, 8, 2, 19, 0, 0, 0, loc).Unix(), next.Unix())
	require.Equal(t, next.Unix(), s.tasks[6].nextRun.Unix())
}

func TestSchedulerFinishTaskDropsStaleVersion(t *testing.T) {
	repo := &fakeTaskConfigRepo{}
	s := NewScheduler(SchedulerConfig{}, SchedulerDeps{UserTaskConfigRepo: repo})
	task := &schedulerTask{schedule: userDB.UserTaskSchedule{TaskConfigID: 5, WindowStartMinute: 0, WindowEndMinute: 24 * 60, CheckIntervalMinutes: 15}, version: 1, index: -1}
	s.versions[5] = 2

	s.finishTask(context.Background(), task, true, nil)

	require.Zero(t, repo.runtimeUpdate.TaskConfigID)
	require.Empty(t, s.queue)
}

func TestSchedulerFinishTaskDoesNotAutoDisableStaleVersion(t *testing.T) {
	repo := &fakeTaskConfigRepo{}
	s := NewScheduler(SchedulerConfig{}, SchedulerDeps{UserTaskConfigRepo: repo})
	staleTask := &schedulerTask{schedule: userDB.UserTaskSchedule{
		TaskConfigID: 12, UserID: 120, TaskType: userDB.TaskTypeGrade,
		WindowStartMinute: 0, WindowEndMinute: 24 * 60, CheckIntervalMinutes: 15, FailCount: 2,
	}, version: 1, index: -1}
	// A user/config refresh has already installed a newer generation while this old run is in flight.
	s.versions[12] = 2

	s.finishTask(context.Background(), staleTask, false, errors.New("old generation failed"))

	require.Zero(t, repo.disableCalls, "a stale in-flight run must not disable the refreshed task configuration")
	require.Zero(t, repo.runtimeUpdate.TaskConfigID)
}

func TestSchedulerFinishTaskPersistsRuntimeAfterSchedulerCancellation(t *testing.T) {
	baseRepo := &fakeTaskConfigRepo{}
	repo := &canceledContextRejectingTaskConfigRepo{fakeTaskConfigRepo: baseRepo}
	s := NewScheduler(SchedulerConfig{}, SchedulerDeps{UserTaskConfigRepo: repo})
	task := &schedulerTask{schedule: userDB.UserTaskSchedule{
		TaskConfigID: 9, UserID: 90, TaskType: userDB.TaskTypeGrade,
		WindowStartMinute: 0, WindowEndMinute: 24 * 60, CheckIntervalMinutes: 15,
	}, index: -1}
	s.mu.Lock()
	s.pushOrReplaceLocked(task)
	s.mu.Unlock()
	heapTask := s.popDue(time.Now().Add(time.Hour))
	require.NotNil(t, heapTask)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // mirrors initScheduler closing Shutdown before Start drains in-flight tasks
	s.finishTask(ctx, heapTask, true, nil)

	require.Equal(t, 9, baseRepo.runtimeUpdate.TaskConfigID, "graceful shutdown must still persist the completed task runtime")
}

func TestSchedulerFinishTaskDoesNotDisableOnShutdownCancellation(t *testing.T) {
	repo := &fakeTaskConfigRepo{}
	s := NewScheduler(SchedulerConfig{}, SchedulerDeps{UserTaskConfigRepo: repo})
	task := &schedulerTask{schedule: userDB.UserTaskSchedule{
		TaskConfigID: 10, UserID: 100, TaskType: userDB.TaskTypeGrade,
		WindowStartMinute: 0, WindowEndMinute: 24 * 60, CheckIntervalMinutes: 15, FailCount: 2,
	}, index: -1}
	s.mu.Lock()
	s.pushOrReplaceLocked(task)
	s.mu.Unlock()
	heapTask := s.popDue(time.Now().Add(time.Hour))
	require.NotNil(t, heapTask)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s.finishTask(ctx, heapTask, false, context.Canceled)

	require.Zero(t, repo.disableCalls, "scheduler shutdown must not consume the task failure budget")
	require.Zero(t, repo.runtimeUpdate.TaskConfigID, "shutdown cancellation is not a completed task outcome")
}

func TestSchedulerDoneClosesAfterCancellation(t *testing.T) {
	repo := &fakeTaskConfigRepo{}
	s := NewScheduler(SchedulerConfig{}, SchedulerDeps{UserTaskConfigRepo: repo})
	ctx, cancel := context.WithCancel(context.Background())

	go s.Start(ctx)
	cancel()

	select {
	case <-s.Done():
	case <-time.After(time.Second):
		t.Fatal("scheduler did not signal shutdown completion")
	}
}

func ptrString(s string) *string { return &s }

// TestTaskConfigServiceDeleteMissingTaskSucceeds 删除「本就无配置」的任务应视为成功（幂等），
// 而非报「删除失败」。
// 回归：GetTaskConfig 曾走裸 gorm.First 返回 gorm.ErrRecordNotFound，而这里用 dbutil.IsNotFound
// 判定——判定不到就落到错误分支，用户删一个不存在的任务会收到 500。
func TestTaskConfigServiceDeleteMissingTaskSucceeds(t *testing.T) {
	taskRepo := &fakeTaskConfigRepo{getCfgErr: dbutil.ErrNotFound}
	queue := &fakeTaskQueue{}
	svc := NewTaskConfigService(TaskConfigDeps{UserTaskConfigRepo: taskRepo, Queue: queue})

	require.NoError(t, svc.DeleteTask(context.Background(), 7, userDB.TaskTypeGrade))
	require.Equal(t, 7, taskRepo.deleteUserID, "未命中仍应执行幂等删除")
	require.Empty(t, queue.removed, "无配置行可移除时不应调用队列移除")
}
