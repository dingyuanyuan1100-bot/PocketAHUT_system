package notification

import (
	"context"
	"time"

	"gorm.io/gorm"
)

const statusPublished = "published"

type Repo struct {
	db *gorm.DB
}

var Default Repo

func SetDB(db *gorm.DB) {
	Default = Repo{db: db}
}

func NewRepo(db *gorm.DB) *Repo {
	return &Repo{db: db}
}

// Create 创建通知
func (r *Repo) Create(ctx context.Context, n *Notification) error {
	return r.db.WithContext(ctx).Create(n).Error
}

// GetByID 根据 ID 查询通知
func (r *Repo) GetByID(ctx context.Context, id int) (*Notification, error) {
	var n Notification
	err := r.db.WithContext(ctx).First(&n, id).Error
	if err != nil {
		return nil, err
	}
	return &n, nil
}

// Update 更新通知
func (r *Repo) Update(ctx context.Context, n *Notification) error {
	return r.db.WithContext(ctx).Save(n).Error
}

// Delete 删除通知
func (r *Repo) Delete(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&Notification{}, id).Error
}

// Count 统计通知数量
func (r *Repo) Count(ctx context.Context, status string) (int64, error) {
	query := r.baseQuery(ctx)
	if status != "" {
		query = r.withStatus(query, status)
	}

	var total int64
	err := query.Count(&total).Error
	return total, err
}

// List 查询通知列表
func (r *Repo) List(ctx context.Context, status string, offset, limit int) ([]Notification, error) {
	query := r.baseQuery(ctx)
	if status != "" {
		query = r.withStatus(query, status)
	}

	var list []Notification
	err := query.
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&list).Error
	return list, err
}

// GetLatestPublished 获取最新已发布通知
func (r *Repo) GetLatestPublished(ctx context.Context) (*Notification, error) {
	var n Notification
	err := r.withStatus(r.baseQuery(ctx), statusPublished).
		Order("created_at DESC").
		First(&n).Error
	if err != nil {
		return nil, err
	}
	return &n, nil
}

// GetLatestPublishedSince 获取指定时间之后的最新已发布通知
func (r *Repo) GetLatestPublishedSince(ctx context.Context, since time.Time) (*Notification, error) {
	var n Notification
	err := r.withStatus(r.baseQuery(ctx), statusPublished).
		Where("created_at >= ?", since).
		Order("created_at DESC").
		First(&n).Error
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func (r *Repo) baseQuery(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Model(&Notification{})
}

func (r *Repo) withStatus(query *gorm.DB, status string) *gorm.DB {
	return query.Where(&Notification{Status: status})
}
