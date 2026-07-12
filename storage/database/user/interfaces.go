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
	UpsertTaskConfig(ctx context.Context, cfg *UserTaskConfig) error
	DeleteTaskConfig(ctx context.Context, userID int, taskType string) error
	GetElectricityConfigsByPushTime(ctx context.Context, hhmm string) ([]UserTaskConfig, error)
	GetEnabledGradeConfigs(ctx context.Context) ([]UserTaskConfig, error)
	GetDueGradeConfigs(ctx context.Context, nowUnix int64) ([]UserTaskConfig, error)
	UpdateTaskConfigCheckTime(ctx context.Context, id int) error
	GetTaskConfig(ctx context.Context, userID int, taskType string) (*UserTaskConfig, error)
}
