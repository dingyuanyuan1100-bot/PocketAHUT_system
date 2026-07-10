package user

import (
	"context"
	"time"
)

// ---------- 用户 CRUD（委托到 DefaultUserRepo） ----------

func CreateUser(ctx context.Context, user *User) error {
	return DefaultUserRepo.CreateUser(ctx, user)
}
func GetUserByUsername(ctx context.Context, username string) (*User, error) {
	return DefaultUserRepo.GetUserByUsername(ctx, username)
}
func GetUserByID(ctx context.Context, id string) (*User, error) {
	return DefaultUserRepo.GetUserByID(ctx, id)
}
func GetUsersByIDs(ctx context.Context, ids []int) (map[int]*User, error) {
	return DefaultUserRepo.GetUsersByIDs(ctx, ids)
}
func GetUserByEmail(ctx context.Context, email string) (*User, error) {
	return DefaultUserRepo.GetUserByEmail(ctx, email)
}
func GetUserByWeChatID(ctx context.Context, wechatID string) (*User, error) {
	return DefaultUserRepo.GetUserByWeChatID(ctx, wechatID)
}
func UpdateLastLoginTime(ctx context.Context, userID int, lastLoginAt int64) error {
	return DefaultUserRepo.UpdateLastLoginTime(ctx, userID, lastLoginAt)
}
func UpdateUserWeChatID(ctx context.Context, userID int, wechatID *string) error {
	return DefaultUserRepo.UpdateUserWeChatID(ctx, userID, wechatID)
}
func UpdateUserQQNumber(ctx context.Context, userID int, qqNumber *string) error {
	return DefaultUserRepo.UpdateUserQQNumber(ctx, userID, qqNumber)
}
func UpdateUserUsername(ctx context.Context, userID int, username string) error {
	return DefaultUserRepo.UpdateUserUsername(ctx, userID, username)
}
func UpdateUserPassword(ctx context.Context, userID int, hashedPassword string) error {
	return DefaultUserRepo.UpdateUserPassword(ctx, userID, hashedPassword)
}
func UpdateUserEmail(ctx context.Context, userID int, email *string) error {
	return DefaultUserRepo.UpdateUserEmail(ctx, userID, email)
}

// ---------- 用户会话 CRUD（委托到 DefaultUserSessionRepo） ----------

func CreateUserSession(ctx context.Context, session *UserSession) error {
	return DefaultUserSessionRepo.CreateUserSession(ctx, session)
}
func GetUserSessionByRefreshTokenHash(ctx context.Context, hash string) (*UserSession, error) {
	return DefaultUserSessionRepo.GetUserSessionByRefreshTokenHash(ctx, hash)
}
func RotateUserSession(ctx context.Context, id int, oldHash, newHash string, expiresAt, usedAt time.Time) error {
	return DefaultUserSessionRepo.RotateUserSession(ctx, id, oldHash, newHash, expiresAt, usedAt)
}
func RevokeUserSessionByRefreshTokenHash(ctx context.Context, hash string, revokedAt time.Time) error {
	return DefaultUserSessionRepo.RevokeUserSessionByRefreshTokenHash(ctx, hash, revokedAt)
}
func RevokeUserSessionsByUserID(ctx context.Context, userID int, revokedAt time.Time) error {
	return DefaultUserSessionRepo.RevokeUserSessionsByUserID(ctx, userID, revokedAt)
}
func DeleteExpiredUserSessions(ctx context.Context, before time.Time, limit int) (int64, error) {
	return DefaultUserSessionRepo.DeleteExpiredUserSessions(ctx, before, limit)
}

// ---------- 任务配置 CRUD（委托到 DefaultUserTaskConfigRepo） ----------

func GetTaskConfigsByUserID(ctx context.Context, userID int) ([]UserTaskConfig, error) {
	return DefaultUserTaskConfigRepo.GetTaskConfigsByUserID(ctx, userID)
}
func UpsertTaskConfig(ctx context.Context, cfg *UserTaskConfig) error {
	return DefaultUserTaskConfigRepo.UpsertTaskConfig(ctx, cfg)
}
func DeleteTaskConfig(ctx context.Context, userID int, taskType string) error {
	return DefaultUserTaskConfigRepo.DeleteTaskConfig(ctx, userID, taskType)
}
func GetElectricityConfigsByPushTime(ctx context.Context, hhmm string) ([]UserTaskConfig, error) {
	return DefaultUserTaskConfigRepo.GetElectricityConfigsByPushTime(ctx, hhmm)
}
func GetDueGradeConfigs(ctx context.Context, nowUnix int64) ([]UserTaskConfig, error) {
	return DefaultUserTaskConfigRepo.GetDueGradeConfigs(ctx, nowUnix)
}
func UpdateTaskConfigCheckTime(ctx context.Context, id int) error {
	return DefaultUserTaskConfigRepo.UpdateTaskConfigCheckTime(ctx, id)
}
func GetTaskConfig(ctx context.Context, userID int, taskType string) (*UserTaskConfig, error) {
	return DefaultUserTaskConfigRepo.GetTaskConfig(ctx, userID, taskType)
}
