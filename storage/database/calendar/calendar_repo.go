package calendar

import (
	"context"

	"gorm.io/gorm"
)

// Repo 校历数据库操作层
type Repo struct{ db *gorm.DB }

func NewRepo(db *gorm.DB) *Repo { return &Repo{db: db} }

// ListPublished 获取已发布活动，按开始日期升序
func (r *Repo) ListPublished(ctx context.Context) ([]CalendarEvent, error) {
	var rows []CalendarEvent
	err := r.db.WithContext(ctx).
		Where("status = ?", StatusPublished).
		Order("start_date asc, sort_order asc, id asc").
		Find(&rows).Error
	return rows, err
}

// AdminList 获取全部活动，按开始日期降序
func (r *Repo) AdminList(ctx context.Context) ([]CalendarEvent, error) {
	var rows []CalendarEvent
	err := r.db.WithContext(ctx).
		Order("start_date desc, id desc").
		Find(&rows).Error
	return rows, err
}

// Get 按 ID 查询活动
func (r *Repo) Get(ctx context.Context, id int) (*CalendarEvent, error) {
	var row CalendarEvent
	err := r.db.WithContext(ctx).First(&row, id).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// Save 创建或更新活动
func (r *Repo) Save(ctx context.Context, row *CalendarEvent) error {
	if row.ID == 0 {
		return r.db.WithContext(ctx).Create(row).Error
	}
	return r.db.WithContext(ctx).Model(row).Updates(map[string]any{
		"title":      row.Title,
		"start_date": row.StartDate,
		"end_date":   row.EndDate,
		"status":     row.Status,
	}).Error
}

// Delete 按 ID 删除活动
func (r *Repo) Delete(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&CalendarEvent{}, id).Error
}

// Count 活动总数
func (r *Repo) Count(ctx context.Context) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&CalendarEvent{}).Count(&n).Error
	return n, err
}
