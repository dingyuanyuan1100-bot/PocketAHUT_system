package notification

import (
	"context"
	"time"
)

// RepoInterface 通知公告 DB 仓库接口。
type RepoInterface interface {
	Create(ctx context.Context, n *Notification) error
	GetByID(ctx context.Context, id int) (*Notification, error)
	Update(ctx context.Context, n *Notification) error
	Delete(ctx context.Context, id int) error
	Count(ctx context.Context, status string) (int64, error)
	List(ctx context.Context, status string, offset, limit int) ([]Notification, error)
	GetLatestPublished(ctx context.Context) (*Notification, error)
	GetLatestPublishedSince(ctx context.Context, since time.Time) (*Notification, error)
}
