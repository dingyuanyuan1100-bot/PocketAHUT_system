package service

import (
	"context"
	"fmt"
	"time"

	"github.com/domye/campus/common"
	notificationDB "github.com/domye/campus/storage/database/notification"
	"github.com/domye/campus/types"
)

const notificationCacheTTL = 5 * time.Minute

type NotificationService struct {
	repo *notificationDB.Repo
}

func NewNotificationService(repo *notificationDB.Repo) *NotificationService {
	return &NotificationService{repo: repo}
}

func (s *NotificationService) invalidateCache(ctx context.Context) {
	if !common.RedisEnabled || common.RDB == nil {
		return
	}
	_ = common.RedisDel(ctx, common.CacheKeyNotificationLatest())
}

// Create 新增通知
func (s *NotificationService) Create(ctx context.Context, req *types.CreateNotificationReq) (*types.NotificationVO, error) {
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
	if err := s.repo.Create(ctx, &n); err != nil {
		return nil, fmt.Errorf("创建通知失败: %w", err)
	}
	s.invalidateCache(ctx)
	return s.toVO(&n), nil
}

// Update 编辑通知
func (s *NotificationService) Update(ctx context.Context, id int, req *types.UpdateNotificationReq) (*types.NotificationVO, error) {
	n, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("通知不存在")
	}
	n.Title = req.Title
	n.Content = req.Content
	n.Status = req.Status
	n.UpdatedAt = time.Now()
	if err := s.repo.Update(ctx, n); err != nil {
		return nil, fmt.Errorf("更新通知失败: %w", err)
	}
	s.invalidateCache(ctx)
	return s.toVO(n), nil
}

// Delete 删除通知
func (s *NotificationService) Delete(ctx context.Context, id int) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("删除通知失败: %w", err)
	}
	s.invalidateCache(ctx)
	return nil
}

// List 通知列表（分页 + 状态筛选）
func (s *NotificationService) List(ctx context.Context, q *types.NotificationQuery) (*types.PaginatedRows, error) {
	total, err := s.repo.Count(ctx, q.Status)
	if err != nil {
		return nil, fmt.Errorf("查询通知总数失败: %w", err)
	}

	list, err := s.repo.List(ctx, q.Status, (q.Page-1)*q.Size, q.Size)
	if err != nil {
		return nil, fmt.Errorf("查询通知列表失败: %w", err)
	}

	rows := make([]types.NotificationVO, len(list))
	for i, n := range list {
		rows[i] = *s.toVO(&n)
	}
	return &types.PaginatedRows{Total: total, Rows: rows}, nil
}

// GetLatest 获取最新一条已发布通知
func (s *NotificationService) GetLatest(ctx context.Context, since string) (*types.LatestNotificationVO, error) {
	cacheKey := common.CacheKeyNotificationLatest()

	if common.RedisEnabled && common.RDB != nil {
		var cached types.LatestNotificationVO
		if err := common.RedisGetJSON(ctx, cacheKey, &cached); err == nil {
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
	}

	var n *notificationDB.Notification
	var err error
	if since != "" {
		if t, errParse := time.ParseInLocation("2006-01-02 15:04:05", since, time.Local); errParse == nil {
			n, err = s.repo.GetLatestPublishedSince(ctx, t)
		} else {
			n, err = s.repo.GetLatestPublished(ctx)
		}
	} else {
		n, err = s.repo.GetLatestPublished(ctx)
	}
	if err != nil {
		return nil, nil // no published notification
	}

	result := s.toLatestVO(n)

	if common.RedisEnabled && common.RDB != nil {
		_ = common.RedisSetJSON(ctx, cacheKey, result, notificationCacheTTL)
	}

	return result, nil
}

func (s *NotificationService) toVO(n *notificationDB.Notification) *types.NotificationVO {
	return &types.NotificationVO{
		ID:        n.ID,
		Title:     n.Title,
		Content:   n.Content,
		Status:    n.Status,
		CreatedAt: n.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: n.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

func (s *NotificationService) toLatestVO(n *notificationDB.Notification) *types.LatestNotificationVO {
	return &types.LatestNotificationVO{
		ID:        n.ID,
		Title:     n.Title,
		Content:   n.Content,
		CreatedAt: n.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}
