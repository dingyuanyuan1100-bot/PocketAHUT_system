package notification

import "time"

// Notification 系统通知
type Notification struct {
	ID        int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Title     string    `json:"title" gorm:"size:128;not null"`
	Content   string    `json:"content" gorm:"size:2048;not null"`
	Status    string    `json:"status" gorm:"size:16;not null;default:'draft';index"` // draft / published
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}
