package notification

import (
	"context"
	"time"
)

// ---------- 包级便捷函数（委托到 Default） ----------

func Create(ctx context.Context, n *Notification) error {
	return Default.Create(ctx, n)
}

func GetByID(ctx context.Context, id int) (*Notification, error) {
	return Default.GetByID(ctx, id)
}

func Update(ctx context.Context, n *Notification) error {
	return Default.Update(ctx, n)
}

func Delete(ctx context.Context, id int) error {
	return Default.Delete(ctx, id)
}

func Count(ctx context.Context, status string) (int64, error) {
	return Default.Count(ctx, status)
}

func List(ctx context.Context, status string, offset, limit int) ([]Notification, error) {
	return Default.List(ctx, status, offset, limit)
}

func GetLatestPublished(ctx context.Context) (*Notification, error) {
	return Default.GetLatestPublished(ctx)
}

func GetLatestPublishedSince(ctx context.Context, since time.Time) (*Notification, error) {
	return Default.GetLatestPublishedSince(ctx, since)
}
