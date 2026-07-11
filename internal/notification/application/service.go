package application

import (
	"context"
	"fmt"
	"time"

	"github.com/domye/campus/common"
	notifDomain "github.com/domye/campus/internal/notification/domain"
	notificationDB "github.com/domye/campus/storage/database/notification"
	notificationCache "github.com/domye/campus/storage/redis/notification"
)

const cacheTTL = 5 * time.Minute

// Service 通知公告服务
type Service struct{}

// NewService 创建通知公告服务
func NewService() *Service {
	return &Service{}
}

func (s *Service) invalidateCache(ctx context.Context) {
	_ = notificationCache.DelLatest(ctx)
}

// Create 新增通知
func (s *Service) Create(ctx context.Context, req *notifDomain.CreateNotificationReq) (*VO, error) {
	now := time.Now()
	n := notificationDB.Notification{
		Title:     req.Title,
		Content:   req.Content,
		Status:    req.Status,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if n.Status == "" {
		n.Status = "draft"
	}
	if err := notificationDB.Create(ctx, &n); err != nil {
		return nil, fmt.Errorf("创建通知失败: %w", err)
	}
	s.invalidateCache(ctx)
	return s.toVO(&n), nil
}

// Update 编辑通知
func (s *Service) Update(ctx context.Context, id int, req *notifDomain.UpdateNotificationReq) (*VO, error) {
	n, err := notificationDB.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("通知不存在")
	}
	n.Title = req.Title
	n.Content = req.Content
	n.Status = req.Status
	n.UpdatedAt = time.Now()
	if err := notificationDB.Update(ctx, n); err != nil {
		return nil, fmt.Errorf("更新通知失败: %w", err)
	}
	s.invalidateCache(ctx)
	return s.toVO(n), nil
}

// Delete 删除通知
func (s *Service) Delete(ctx context.Context, id int) error {
	if err := notificationDB.Delete(ctx, id); err != nil {
		return fmt.Errorf("删除通知失败: %w", err)
	}
	s.invalidateCache(ctx)
	return nil
}

// List 通知列表
func (s *Service) List(ctx context.Context, q *Query) (*common.PaginatedRows, error) {
	total, err := notificationDB.Count(ctx, q.Status)
	if err != nil {
		return nil, fmt.Errorf("查询通知总数失败: %w", err)
	}

	list, err := notificationDB.List(ctx, q.Status, (q.Page-1)*q.Size, q.Size)
	if err != nil {
		return nil, fmt.Errorf("查询通知列表失败: %w", err)
	}

	rows := make([]VO, len(list))
	for i, n := range list {
		rows[i] = *s.toVO(&n)
	}
	return &common.PaginatedRows{Total: total, Rows: rows}, nil
}

// GetLatest 获取最新通知
func (s *Service) GetLatest(ctx context.Context, since string) (*LatestVO, error) {
	var cached LatestVO
	if err := notificationCache.GetLatest(ctx, &cached); err == nil {
		if since == "" {
			return &cached, nil
		}
		sinceTime, err := time.ParseInLocation("2006-01-02 15:04:05", since, time.Local)
		if err != nil {
			return &cached, nil
		}
		cachedTime, _ := time.ParseInLocation("2006-01-02 15:04:05", cached.CreatedAt, time.Local)
		if !cachedTime.Before(sinceTime) {
			return &cached, nil
		}
	}

	var n *notificationDB.Notification
	var err error
	if since != "" {
		if t, errParse := time.ParseInLocation("2006-01-02 15:04:05", since, time.Local); errParse == nil {
			n, err = notificationDB.GetLatestPublishedSince(ctx, t)
		} else {
			n, err = notificationDB.GetLatestPublished(ctx)
		}
	} else {
		n, err = notificationDB.GetLatestPublished(ctx)
	}
	if err != nil {
		return nil, nil
	}

	result := s.toLatestVO(n)
	_ = notificationCache.SetLatest(ctx, result, cacheTTL)
	return result, nil
}

func (s *Service) toVO(n *notificationDB.Notification) *VO {
	return &VO{
		ID:        n.ID,
		Title:     n.Title,
		Content:   n.Content,
		Status:    n.Status,
		CreatedAt: n.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: n.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

func (s *Service) toLatestVO(n *notificationDB.Notification) *LatestVO {
	return &LatestVO{
		ID:        n.ID,
		Title:     n.Title,
		Content:   n.Content,
		CreatedAt: n.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}
