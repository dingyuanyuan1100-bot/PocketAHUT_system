package calendar

import "time"

// 活动状态常量
const (
	StatusDraft     = "draft"     // 草稿 — 前端不可见
	StatusPublished = "published" // 已发布 — 前端可见
)

// CalendarEvent 校历活动
type CalendarEvent struct {
	ID        int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Title     string    `json:"title" gorm:"size:64;not null"`                      // 活动标题
	StartDate string    `json:"start_date" gorm:"type:varchar(10);not null;index"`  // 开始日期 YYYY-MM-DD（字符串存储，字典序=时间序）
	EndDate   string    `json:"end_date" gorm:"type:varchar(10);not null"`          // 结束日期（含），单日活动=开始日期
	Status    string    `json:"status" gorm:"size:16;not null;default:draft;index"` // draft / published
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

func (CalendarEvent) TableName() string { return "calendar_events" }
