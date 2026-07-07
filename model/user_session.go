package model

import (
	"context"
	"time"

	"gorm.io/gorm"
)

type UserSession struct {
	ID               int64      `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID           int        `json:"user_id" gorm:"index;not null"`
	RefreshTokenHash string     `json:"-" gorm:"size:64;uniqueIndex;not null"`
	ExpiresAt        time.Time  `json:"expires_at" gorm:"index;not null"`
	RevokedAt        *time.Time `json:"revoked_at" gorm:"index"`
	LastUsedAt       *time.Time `json:"last_used_at"`
	CreatedAt        time.Time  `json:"created_at" gorm:"not null;autoCreateTime"`
	UpdatedAt        time.Time  `json:"updated_at" gorm:"not null;autoUpdateTime"`
}

func CreateUserSession(ctx context.Context, session *UserSession) error {
	return db.WithContext(ctx).Create(session).Error
}

func GetUserSessionByRefreshTokenHash(ctx context.Context, hash string) (*UserSession, error) {
	var session UserSession
	err := db.WithContext(ctx).Where("refresh_token_hash = ?", hash).First(&session).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

func RotateUserSession(ctx context.Context, id int64, oldHash, newHash string, expiresAt, usedAt time.Time) error {
	result := db.WithContext(ctx).Model(&UserSession{}).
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

func RevokeUserSessionByRefreshTokenHash(ctx context.Context, hash string, revokedAt time.Time) error {
	return db.WithContext(ctx).Model(&UserSession{}).
		Where("refresh_token_hash = ? AND revoked_at IS NULL", hash).
		Update("revoked_at", revokedAt).Error
}

func RevokeUserSessionsByUserID(ctx context.Context, userID int, revokedAt time.Time) error {
	return db.WithContext(ctx).Model(&UserSession{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", revokedAt).Error
}

func DeleteExpiredUserSessions(ctx context.Context, before time.Time, limit int) (int64, error) {
	if limit <= 0 {
		limit = 1000
	}
	result := db.WithContext(ctx).Exec(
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
