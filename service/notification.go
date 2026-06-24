package service

import (
	"fmt"
	"time"

	"github.com/domye/campus/model"
	"github.com/domye/campus/types"
	"gorm.io/gorm"
)

type NotificationService struct {
	db *gorm.DB
}

func NewNotificationService() *NotificationService {
	return &NotificationService{db: model.GetDB()}
}

// Create 新增通知
func (s *NotificationService) Create(req *types.CreateNotificationReq) (*types.NotificationVO, error) {
	now := time.Now()
	n := model.Notification{
		Title:     req.Title,
		Content:   req.Content,
		Status:    req.Status,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if n.Status == "" {
		n.Status = "draft"
	}
	if err := s.db.Create(&n).Error; err != nil {
		return nil, fmt.Errorf("创建通知失败: %w", err)
	}
	return s.toVO(&n), nil
}

// Update 编辑通知
func (s *NotificationService) Update(id int, req *types.UpdateNotificationReq) (*types.NotificationVO, error) {
	n, err := s.getByID(id)
	if err != nil {
		return nil, err
	}
	n.Title = req.Title
	n.Content = req.Content
	n.Status = req.Status
	n.UpdatedAt = time.Now()
	if err := s.db.Save(n).Error; err != nil {
		return nil, fmt.Errorf("更新通知失败: %w", err)
	}
	return s.toVO(n), nil
}

// Delete 删除通知
func (s *NotificationService) Delete(id int) error {
	if err := s.db.Delete(&model.Notification{}, id).Error; err != nil {
		return fmt.Errorf("删除通知失败: %w", err)
	}
	return nil
}

// List 通知列表（分页 + 状态筛选）
func (s *NotificationService) List(q *types.NotificationQuery) (*types.PaginatedRows, error) {
	query := s.db.Model(&model.Notification{})
	if q.Status != "" {
		query = query.Where("status = ?", q.Status)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("查询通知总数失败: %w", err)
	}

	var list []model.Notification
	if err := query.Order("created_at DESC").
		Offset((q.Page - 1) * q.Size).
		Limit(q.Size).
		Find(&list).Error; err != nil {
		return nil, fmt.Errorf("查询通知列表失败: %w", err)
	}

	rows := make([]types.NotificationVO, len(list))
	for i, n := range list {
		rows[i] = *s.toVO(&n)
	}
	return &types.PaginatedRows{Total: total, Rows: rows}, nil
}

// GetLatest 获取最新一条已发布通知
func (s *NotificationService) GetLatest() (*types.LatestNotificationVO, error) {
	var n model.Notification
	err := s.db.Where("status = ?", "published").
		Order("created_at DESC").
		First(&n).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询最新通知失败: %w", err)
	}
	return s.toLatestVO(&n), nil
}

func (s *NotificationService) getByID(id int) (*model.Notification, error) {
	var n model.Notification
	if err := s.db.First(&n, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("通知不存在")
		}
		return nil, fmt.Errorf("查询通知失败: %w", err)
	}
	return &n, nil
}

func (s *NotificationService) toVO(n *model.Notification) *types.NotificationVO {
	return &types.NotificationVO{
		ID:        n.ID,
		Title:     n.Title,
		Content:   n.Content,
		Status:    n.Status,
		CreatedAt: n.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: n.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

func (s *NotificationService) toLatestVO(n *model.Notification) *types.LatestNotificationVO {
	return &types.LatestNotificationVO{
		ID:        n.ID,
		Title:     n.Title,
		Content:   n.Content,
		CreatedAt: n.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}
