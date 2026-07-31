package user

import (
	"context"
	"time"
)

// UserRepoInterface 用户仓库接口
type UserRepoInterface interface {
	CreateUser(ctx context.Context, user *User) error
	GetUserByUsername(ctx context.Context, username string) (*User, error)
	GetUserByID(ctx context.Context, id string) (*User, error)
	GetUsersByIDs(ctx context.Context, ids []int) (map[int]*User, error)
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	GetUserByWeChatID(ctx context.Context, wechatID string) (*User, error)
	UpdateLastLoginTime(ctx context.Context, userID int, lastLoginAt int64) error
	UpdateUserWeChatID(ctx context.Context, userID int, wechatID *string) error
	UpdateUserQQNumber(ctx context.Context, userID int, qqNumber *string) error
	UpdateUserUsername(ctx context.Context, userID int, username string) error
	UpdateUserPassword(ctx context.Context, userID int, hashedPassword string) error
	UpdateUserEmail(ctx context.Context, userID int, email *string) error
}

// UserSessionRepoInterface 用户会话仓库接口
type UserSessionRepoInterface interface {
	CreateUserSession(ctx context.Context, session *UserSession) error
	GetUserSessionByRefreshTokenHash(ctx context.Context, hash string) (*UserSession, error)
	RotateUserSession(ctx context.Context, id int, oldHash, newHash string, expiresAt, usedAt time.Time) error
	RevokeUserSessionByRefreshTokenHash(ctx context.Context, hash string, revokedAt time.Time) error
	RevokeUserSessionsByUserID(ctx context.Context, userID int, revokedAt time.Time) error
	DeleteExpiredUserSessions(ctx context.Context, before time.Time, limit int) (int64, error)
}

// UserTaskConfigRepoInterface 用户任务配置仓库接口
type UserTaskConfigRepoInterface interface {
	GetTaskConfigsByUserID(ctx context.Context, userID int) ([]UserTaskConfig, error)
	GetTaskConfig(ctx context.Context, userID int, taskType string) (*UserTaskConfig, error)
	GetTaskConfigID(ctx context.Context, userID int, taskType string) (int, error)
	DeleteTaskConfig(ctx context.Context, userID int, taskType string) error
	DisableTaskConfig(ctx context.Context, taskConfigID int) error
	ListEnabledTaskSchedules(ctx context.Context) ([]UserTaskSchedule, error)
	GetTaskScheduleByID(ctx context.Context, taskConfigID int) (*UserTaskSchedule, error)
	EnsureTaskRuntime(ctx context.Context, taskConfigID int, nextRunAt int64) error
	EnsureTaskRuntimes(ctx context.Context, seeds []TaskRuntimeSeed) error
	UpdateTaskRuntimeNextRunAt(ctx context.Context, taskConfigID int, nextRunAt int64) error
	UpdateTaskRuntimeAfterRun(ctx context.Context, input TaskRuntimeUpdate) error
}

// UserElectricityTaskConfigRepoInterface 用户电费任务配置仓库接口
type UserElectricityTaskConfigRepoInterface interface {
	CreateElectricityTask(ctx context.Context, input UserElectricityTaskCreate) error
	GetElectricityTaskConfig(ctx context.Context, userID int) (*UserElectricityTaskResult, error)
	UpsertElectricityTask(ctx context.Context, input UserElectricityTaskUpdate) error
	DeleteElectricityTaskConfig(ctx context.Context, userID int) error
}

// UserGradeTaskConfigRepoInterface 用户成绩任务配置仓库接口
type UserGradeTaskConfigRepoInterface interface {
	CreateGradeTask(ctx context.Context, input UserGradeTaskCreate) error
	GetGradeTaskConfig(ctx context.Context, userID int) (*UserGradeTaskResult, error)
	UpsertGradeTask(ctx context.Context, input UserGradeTaskUpdate) error
	DeleteGradeTaskConfig(ctx context.Context, userID int) error
}
