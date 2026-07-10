package service

import (
	"context"
	"fmt"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/storage/database"
	notificationDB "github.com/domye/campus/storage/database/notification"
	"github.com/domye/campus/types"
	"gorm.io/gorm"
)

const notificationCacheTTL = 5 * time.Minute

type NotificationService struct {
	db *gorm.DB
}

func NewNotificationService() *NotificationService {
	return &NotificationService{db: database.GetDB()}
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
	if err := s.db.WithContext(ctx).Create(&n).Error; err != nil {
		return nil, fmt.Errorf("创建通知失败: %w", err)
	}
	s.invalidateCache(ctx)
	return s.toVO(&n), nil
}

// Update 编辑通知
func (s *NotificationService) Update(ctx context.Context, id int, req *types.UpdateNotificationReq) (*types.NotificationVO, error) {
	n, err := s.getByID(id)
	if err != nil {
		return nil, err
	}
	n.Title = req.Title
	n.Content = req.Content
	n.Status = req.Status
	n.UpdatedAt = time.Now()
	if err := s.db.WithContext(ctx).Save(n).Error; err != nil {
		return nil, fmt.Errorf("更新通知失败: %w", err)
	}
	s.invalidateCache(ctx)
	return s.toVO(n), nil
}

// Delete 删除通知
func (s *NotificationService) Delete(ctx context.Context, id int) error {
	if err := s.db.WithContext(ctx).Delete(&notificationDB.Notification{}, id).Error; err != nil {
		return fmt.Errorf("删除通知失败: %w", err)
	}
	s.invalidateCache(ctx)
	return nil
}

// List 通知列表（分页 + 状态筛选）
func (s *NotificationService) List(ctx context.Context, q *types.NotificationQuery) (*types.PaginatedRows, error) {
	query := s.db.WithContext(ctx).Model(&notificationDB.Notification{})
	if q.Status != "" {
		query = query.Where("status = ?", q.Status)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("查询通知总数失败: %w", err)
	}

	var list []notificationDB.Notification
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
// since 为 ISO 时间戳，指定后仅返回此时间之后发布的通知
func (s *NotificationService) GetLatest(ctx context.Context, since string) (*types.LatestNotificationVO, error) {
	cacheKey := common.CacheKeyNotificationLatest()

	// 优先走 Redis 缓存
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

	// 缓存未命中 → 查数据库
	query := s.db.WithContext(ctx).Where("status = ?", "published")
	if since != "" {
		if t, err := time.ParseInLocation("2006-01-02 15:04:05", since, time.Local); err == nil {
			query = query.Where("created_at >= ?", t)
		}
	}

	var n notificationDB.Notification
	err := query.Order("created_at DESC").First(&n).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询最新通知失败: %w", err)
	}

	result := s.toLatestVO(&n)

	// 回写缓存
	if common.RedisEnabled && common.RDB != nil {
		_ = common.RedisSetJSON(ctx, cacheKey, result, notificationCacheTTL)
	}

	return result, nil
}

func (s *NotificationService) getByID(id int) (*notificationDB.Notification, error) {
	var n notificationDB.Notification
	if err := s.db.First(&n, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("通知不存在")
		}
		return nil, fmt.Errorf("查询通知失败: %w", err)
	}
	return &n, nil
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
