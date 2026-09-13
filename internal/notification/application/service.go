package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	notifDomain "github.com/domye/campus/internal/notification/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/logger"
	notificationDB "github.com/domye/campus/storage/database/notification"
	notificationCache "github.com/domye/campus/storage/redis/notification"
	"gorm.io/gorm"
)

const cacheTTL = 5 * time.Minute

// Service 通知公告服务
type Service struct {
	dbRepo    notificationDB.RepoInterface
	cacheRepo notificationCache.CacheRepoInterface
}

// NewService 创建通知公告服务
func NewService(dbRepo notificationDB.RepoInterface, cacheRepo notificationCache.CacheRepoInterface) *Service {
	return &Service{dbRepo: dbRepo, cacheRepo: cacheRepo}
}

func (s *Service) invalidateCache(ctx context.Context) {
	_ = s.cacheRepo.DelLatest(ctx)
}

// toEntity 将 DB 模型转换为领域实体。
func toEntity(n *notificationDB.Notification) *notifDomain.NotificationEntity {
	if n == nil {
		return nil
	}
	return &notifDomain.NotificationEntity{
		ID:        n.ID,
		Title:     n.Title,
		Content:   n.Content,
		Status:    n.Status,
		CreatedAt: n.CreatedAt,
		UpdatedAt: n.UpdatedAt,
	}
}

// Create 新增通知
func (s *Service) Create(ctx context.Context, req *notifDomain.CreateNotificationReq) (*VO, error) {
	entity := notifDomain.NewNotification(req.Title, req.Content, req.Status)
	n := &notificationDB.Notification{
		Title:     entity.Title,
		Content:   entity.Content,
		Status:    entity.Status,
		CreatedAt: entity.CreatedAt,
		UpdatedAt: entity.UpdatedAt,
	}
	if err := s.dbRepo.Create(ctx, n); err != nil {
		return nil, fmt.Errorf("创建通知失败: %w", err)
	}
	entity.ID = n.ID
	s.invalidateCache(ctx)
	result := entity.ToVO()
	return &result, nil
}

// Update 编辑通知
func (s *Service) Update(ctx context.Context, id int, req *notifDomain.UpdateNotificationReq) (*VO, error) {
	n, err := s.dbRepo.GetByID(ctx, id)
	if err != nil {
		return nil, apperror.NewAppError(apperror.ErrCodeNotFound, "通知不存在")
	}
	entity := toEntity(n)
	entity.Update(req.Title, req.Content, req.Status)
	n.Title = entity.Title
	n.Content = entity.Content
	n.Status = entity.Status
	n.UpdatedAt = entity.UpdatedAt
	if err := s.dbRepo.Update(ctx, n); err != nil {
		return nil, fmt.Errorf("更新通知失败: %w", err)
	}
	s.invalidateCache(ctx)
	result := entity.ToVO()
	return &result, nil
}

// Delete 删除通知
func (s *Service) Delete(ctx context.Context, id int) error {
	if err := s.dbRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("删除通知失败: %w", err)
	}
	s.invalidateCache(ctx)
	return nil
}

// List 通知列表
func (s *Service) List(ctx context.Context, q *Query) (*httputil.PaginatedRows, error) {
	total, err := s.dbRepo.Count(ctx, q.Status)
	if err != nil {
		return nil, fmt.Errorf("查询通知总数失败: %w", err)
	}

	list, err := s.dbRepo.List(ctx, q.Status, (q.Page-1)*q.Size, q.Size)
	if err != nil {
		return nil, fmt.Errorf("查询通知列表失败: %w", err)
	}

	rows := make([]VO, len(list))
	for i, n := range list {
		rows[i] = toEntity(&n).ToVO()
	}
	return &httputil.PaginatedRows{Total: total, Rows: rows}, nil
}

// GetLatest 获取最新通知
func (s *Service) GetLatest(ctx context.Context, since string) (*LatestVO, error) {
	var cached LatestVO
	if err := s.cacheRepo.GetLatest(ctx, &cached); err == nil {
		entity := &notifDomain.NotificationEntity{}
		if cached.CreatedAt != "" {
			entity.CreatedAt = constants.ParseLocalTime(cached.CreatedAt)
		}
		if entity.IsNewerThan(since) {
			return &cached, nil
		}
	}

	var n *notificationDB.Notification
	var err error
	if since != "" {
		if t := constants.ParseLocalTime(since); !t.IsZero() {
			n, err = s.dbRepo.GetLatestPublishedSince(ctx, t)
		} else {
			n, err = s.dbRepo.GetLatestPublished(ctx)
		}
	} else {
		n, err = s.dbRepo.GetLatestPublished(ctx)
	}
	if err != nil {
		// 无已发布通知是正常状态，返回空视图而非错误。
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &LatestVO{}, nil
		}
		return nil, err
	}

	entity := &notifDomain.NotificationEntity{
		ID:        n.ID,
		Title:     n.Title,
		Content:   n.Content,
		CreatedAt: n.CreatedAt,
	}
	result := entity.ToLatestVO()
	if err := s.cacheRepo.SetLatest(ctx, &result, cacheTTL); err != nil {
		logger.SysError("写入最新公告缓存失败: " + err.Error())
	}
	return &result, nil
}
