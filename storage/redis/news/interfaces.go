package news

import (
	"context"
	"time"
)

// NewsCacheRepoInterface 新闻缓存仓库接口
type NewsCacheRepoInterface interface {
	GetList(ctx context.Context, newsType string, dest any) error
	SetList(ctx context.Context, newsType string, val any, ttl time.Duration) error
	GetArticle(ctx context.Context, urlHash string, viaVPN bool, dest any) error
	SetArticle(ctx context.Context, urlHash string, viaVPN bool, val any, ttl time.Duration) error
}
