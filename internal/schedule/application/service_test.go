package application

import (
	"context"
	"errors"
	"strconv"
	"testing"

	userDB "github.com/domye/campus/storage/database/user"
	"github.com/stretchr/testify/require"
)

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
func (r *fakeUserRepo) UpdateUserQQNumber(ctx context.Context, userID int, qqNumber *string) error {
	return nil
}
func (r *fakeUserRepo) UpdateUserUsername(ctx context.Context, userID int, username string) error {
	return nil
}
func (r *fakeUserRepo) UpdateUserPassword(ctx context.Context, userID int, hashedPassword string) error {
	return nil
}
func (r *fakeUserRepo) UpdateUserEmail(ctx context.Context, userID int, email *string) error {
	return nil
}

type fakeTaskConfigRepo struct {
	configs      []userDB.UserTaskConfig
	deleteUserID int
	deleteType   string
	err          error
}

func (r *fakeTaskConfigRepo) GetTaskConfigsByUserID(ctx context.Context, userID int) ([]userDB.UserTaskConfig, error) {
	return r.configs, r.err
}
func (r *fakeTaskConfigRepo) GetTaskConfig(ctx context.Context, userID int, taskType string) (*userDB.UserTaskConfig, error) {
	return nil, nil
}
func (r *fakeTaskConfigRepo) DeleteTaskConfig(ctx context.Context, userID int, taskType string) error {
	r.deleteUserID = userID
	r.deleteType = taskType
	return r.err
}
func (r *fakeTaskConfigRepo) ListEnabledTaskSchedules(ctx context.Context) ([]userDB.UserTaskSchedule, error) {
	return nil, nil
}
func (r *fakeTaskConfigRepo) GetTaskScheduleByID(ctx context.Context, taskConfigID int) (*userDB.UserTaskSchedule, error) {
	return nil, nil
}
func (r *fakeTaskConfigRepo) EnsureTaskRuntime(ctx context.Context, taskConfigID int, nextRunAt int64) error {
	return nil
}
func (r *fakeTaskConfigRepo) EnsureTaskRuntimes(ctx context.Context, seeds []userDB.TaskRuntimeSeed) error {
	return nil
}
func (r *fakeTaskConfigRepo) UpdateTaskRuntimeNextRunAt(ctx context.Context, taskConfigID int, nextRunAt int64) error {
	return nil
}
func (r *fakeTaskConfigRepo) UpdateTaskRuntimeAfterRun(ctx context.Context, input userDB.TaskRuntimeUpdate) error {
	return nil
}

type fakeElectricityTaskRepo struct {
	last userDB.UserElectricityTaskUpdate
	err  error
}

func (r *fakeElectricityTaskRepo) CreateElectricityTask(ctx context.Context, input userDB.UserElectricityTaskCreate) error {
	return nil
}
func (r *fakeElectricityTaskRepo) GetElectricityTaskConfig(ctx context.Context, userID int) (*userDB.UserElectricityTaskResult, error) {
	return nil, nil
}
func (r *fakeElectricityTaskRepo) UpsertElectricityTask(ctx context.Context, input userDB.UserElectricityTaskUpdate) error {
	r.last = input
	return r.err
}
func (r *fakeElectricityTaskRepo) DeleteElectricityTaskConfig(ctx context.Context, userID int) error {
	return nil
}

type fakeGradeTaskRepo struct {
	last userDB.UserGradeTaskUpdate
	err  error
}

func (r *fakeGradeTaskRepo) CreateGradeTask(ctx context.Context, input userDB.UserGradeTaskCreate) error {
	return nil
}
func (r *fakeGradeTaskRepo) GetGradeTaskConfig(ctx context.Context, userID int) (*userDB.UserGradeTaskResult, error) {
	return nil, nil
}
func (r *fakeGradeTaskRepo) UpsertGradeTask(ctx context.Context, input userDB.UserGradeTaskUpdate) error {
	r.last = input
	return r.err
}
func (r *fakeGradeTaskRepo) DeleteGradeTaskConfig(ctx context.Context, userID int) error { return nil }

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
			svc := NewTaskConfigService(repo, nil, nil, nil)

			got, err := svc.HasBoundEmail(ctx, i+1)

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestTaskConfigServiceHasBoundEmailPropagatesError(t *testing.T) {
	wantErr := errors.New("db down")
	svc := NewTaskConfigService(&fakeUserRepo{err: wantErr}, nil, nil, nil)

	got, err := svc.HasBoundEmail(context.Background(), 1)

	require.False(t, got)
	require.ErrorIs(t, err, wantErr)
}

func TestTaskConfigServiceListTasksMapsRepositoryModels(t *testing.T) {
	repo := &fakeTaskConfigRepo{configs: []userDB.UserTaskConfig{
		{TaskType: userDB.TaskTypeElectricity, Enabled: true, WindowStartMinute: 480, WindowEndMinute: 720, CheckIntervalMinutes: 30},
		{TaskType: userDB.TaskTypeGrade, Enabled: false, WindowStartMinute: 60, WindowEndMinute: 120, CheckIntervalMinutes: 1440},
	}}
	svc := NewTaskConfigService(nil, repo, nil, nil)

	got, err := svc.ListTasks(context.Background(), 42)

	require.NoError(t, err)
	require.Equal(t, []TaskConfigResponse{
		{TaskType: userDB.TaskTypeElectricity, Enabled: true, WindowStartMinute: 480, WindowEndMinute: 720, CheckIntervalMinutes: 30},
		{TaskType: userDB.TaskTypeGrade, Enabled: false, WindowStartMinute: 60, WindowEndMinute: 120, CheckIntervalMinutes: 1440},
	}, got.Tasks)
}

func TestTaskConfigServiceUpsertsAndDeletes(t *testing.T) {
	air := 12.5
	room := 20.0
	elecRepo := &fakeElectricityTaskRepo{}
	gradeRepo := &fakeGradeTaskRepo{}
	taskRepo := &fakeTaskConfigRepo{}
	svc := NewTaskConfigService(nil, taskRepo, elecRepo, gradeRepo)
	ctx := context.Background()

	err := svc.UpsertElectricityTask(ctx, 7, UpsertElectricityRequest{
		Enabled: true, WindowStartMinute: 10, WindowEndMinute: 20, CheckIntervalMinutes: 5,
		AirRemindThreshold: &air, RoomRemindThreshold: &room,
	})
	require.NoError(t, err)
	require.Equal(t, userDB.UserElectricityTaskUpdate{
		UserID: 7, Enabled: true, WindowStartMinute: 10, WindowEndMinute: 20, CheckIntervalMinutes: 5,
		AirRemindThreshold: &air, RoomRemindThreshold: &room,
	}, elecRepo.last)

	err = svc.UpsertGradeTask(ctx, 8, UpsertGradeRequest{Enabled: true, WindowStartMinute: 30, WindowEndMinute: 40, CheckIntervalMinutes: 15})
	require.NoError(t, err)
	require.Equal(t, userDB.UserGradeTaskUpdate{UserID: 8, Enabled: true, WindowStartMinute: 30, WindowEndMinute: 40, CheckIntervalMinutes: 15}, gradeRepo.last)

	err = svc.DeleteTask(ctx, 9, userDB.TaskTypeGrade)
	require.NoError(t, err)
	require.Equal(t, 9, taskRepo.deleteUserID)
	require.Equal(t, userDB.TaskTypeGrade, taskRepo.deleteType)
}

func ptrString(s string) *string { return &s }
