package user

import "time"

type UserSession struct {
	ID               int        `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID           int        `json:"user_id" gorm:"index;not null"`
	RefreshTokenHash string     `json:"-" gorm:"size:64;uniqueIndex;not null"`
	ExpiresAt        time.Time  `json:"expires_at" gorm:"index;not null"`
	RevokedAt        *time.Time `json:"revoked_at" gorm:"index"`
	LastUsedAt       *time.Time `json:"last_used_at"`
	CreatedAt        time.Time  `json:"created_at" gorm:"not null;autoCreateTime"`
	UpdatedAt        time.Time  `json:"updated_at" gorm:"not null;autoUpdateTime"`
}
