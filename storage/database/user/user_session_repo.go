package user

import (
	"context"
	"time"

	"gorm.io/gorm"
)

type UserSessionRepo struct {
	db *gorm.DB
}

func newUserSessionRepo(db *gorm.DB) UserSessionRepo {
	return UserSessionRepo{db}
}

// CreateUserSession 创建用户会话
func (r UserSessionRepo) CreateUserSession(ctx context.Context, session *UserSession) error {
	return r.db.WithContext(ctx).Create(session).Error
}

// GetUserSessionByRefreshTokenHash 根据 refresh token hash 查询用户会话
func (r UserSessionRepo) GetUserSessionByRefreshTokenHash(ctx context.Context, hash string) (*UserSession, error) {
	var session UserSession
	err := r.db.WithContext(ctx).Where("refresh_token_hash = ?", hash).First(&session).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

// RotateUserSession 轮换用户会话 refresh token
func (r UserSessionRepo) RotateUserSession(ctx context.Context, id int, oldHash, newHash string, expiresAt, usedAt time.Time) error {
	result := r.db.WithContext(ctx).Model(&UserSession{}).
		Where("id = ? AND refresh_token_hash = ? AND revoked_at IS NULL", id, oldHash).
		Updates(map[string]any{
			"refresh_token_hash": newHash,
			"expires_at":         expiresAt,
			"last_used_at":       usedAt,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// RevokeUserSessionByRefreshTokenHash 根据 refresh token hash 撤销用户会话
func (r UserSessionRepo) RevokeUserSessionByRefreshTokenHash(ctx context.Context, hash string, revokedAt time.Time) error {
	return r.db.WithContext(ctx).Model(&UserSession{}).
		Where("refresh_token_hash = ? AND revoked_at IS NULL", hash).
		Update("revoked_at", revokedAt).Error
}

// RevokeUserSessionsByUserID 撤销指定用户的全部活跃会话
func (r UserSessionRepo) RevokeUserSessionsByUserID(ctx context.Context, userID int, revokedAt time.Time) error {
	return r.db.WithContext(ctx).Model(&UserSession{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", revokedAt).Error
}

// DeleteExpiredUserSessions 分批删除过期会话
func (r UserSessionRepo) DeleteExpiredUserSessions(ctx context.Context, before time.Time, limit int) (int64, error) {
	if limit <= 0 {
		limit = 1000
	}

	result := r.db.WithContext(ctx).Exec(
		`DELETE FROM user_sessions
		WHERE id IN (
			SELECT id FROM user_sessions
			WHERE expires_at < ?
			ORDER BY id
			LIMIT ?
		)`,
		before,
		limit,
	)

	return result.RowsAffected, result.Error
}
