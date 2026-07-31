package domain

import (
	"time"

	"github.com/domye/campus/pkg/constants"
)

// CreateNotificationReq 新增通知请求
type CreateNotificationReq struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Status  string `json:"status"` // draft / published
}

// UpdateNotificationReq 编辑通知请求
type UpdateNotificationReq struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Status  string `json:"status"`
}

// NotificationVO 通知视图
type NotificationVO struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// LatestNotificationVO 最新通知（客户端用）
type LatestNotificationVO struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

// NotificationQuery 通知列表查询参数
type NotificationQuery struct {
	Page   int    `form:"page"`
	Size   int    `form:"size"`
	Status string `form:"status"` // draft / published，为空则查全部
}

// ========== 领域实体与行为 ==========

// NotificationEntity 通知领域实体，封装业务行为。
type NotificationEntity struct {
	ID        int
	Title     string
	Content   string
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewNotification 创建通知领域实体（封装默认状态逻辑）。
func NewNotification(title, content, status string) *NotificationEntity {
	if status == "" {
		status = "draft"
	}
	now := time.Now()
	return &NotificationEntity{
		Title:     title,
		Content:   content,
		Status:    status,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// Update 应用更新请求到实体。
func (n *NotificationEntity) Update(title, content, status string) {
	n.Title = title
	n.Content = content
	n.Status = status
	n.UpdatedAt = time.Now()
}

// ToVO 转换为通知视图对象。
func (n *NotificationEntity) ToVO() NotificationVO {
	return NotificationVO{
		ID:        n.ID,
		Title:     n.Title,
		Content:   n.Content,
		Status:    n.Status,
		CreatedAt: n.CreatedAt.Format(constants.TimeFormatDateTime),
		UpdatedAt: n.UpdatedAt.Format(constants.TimeFormatDateTime),
	}
}

// ToLatestVO 转换为最新通知视图。
func (n *NotificationEntity) ToLatestVO() LatestNotificationVO {
	return LatestNotificationVO{
		ID:        n.ID,
		Title:     n.Title,
		Content:   n.Content,
		CreatedAt: n.CreatedAt.Format(constants.TimeFormatDateTime),
	}
}

// IsNewerThan 判断通知是否比 since 时间更新。
// since 为空时返回 true。
func (n *NotificationEntity) IsNewerThan(since string) bool {
	if since == "" {
		return true
	}
	sinceTime := constants.ParseLocalTime(since)
	if sinceTime.IsZero() {
		return true
	}
	return !n.CreatedAt.Before(sinceTime)
}
