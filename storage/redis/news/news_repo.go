package news

import (
	"context"
	"fmt"
	"time"

	"github.com/domye/campus/storage/redis"
)

const (
	listKeyPrefix    = "cache:news:list:%s"
	articleKeyPrefix = "cache:news:article:%s:%s"
)

// NewsCacheRepo 新闻缓存操作
type NewsCacheRepo struct{}

func NewNewsCacheRepo() *NewsCacheRepo {
	return &NewsCacheRepo{}
}

// ---------- 新闻列表 ----------

func (r *NewsCacheRepo) GetList(ctx context.Context, newsType string, dest any) error {
	return redis.GetJSON(ctx, fmt.Sprintf(listKeyPrefix, newsType), dest)
}

func (r *NewsCacheRepo) SetList(ctx context.Context, newsType string, val any, ttl time.Duration) error {
	return redis.SetJSON(ctx, fmt.Sprintf(listKeyPrefix, newsType), val, ttl)
}

// ---------- 新闻文章 ----------

func (r *NewsCacheRepo) GetArticle(ctx context.Context, urlHash string, viaVPN bool, dest any) error {
	suffix := "direct"
	if viaVPN {
		suffix = "vpn"
	}
	return redis.GetJSON(ctx, fmt.Sprintf(articleKeyPrefix, urlHash, suffix), dest)
}

func (r *NewsCacheRepo) SetArticle(ctx context.Context, urlHash string, viaVPN bool, val any, ttl time.Duration) error {
	suffix := "direct"
	if viaVPN {
		suffix = "vpn"
	}
	return redis.SetJSON(ctx, fmt.Sprintf(articleKeyPrefix, urlHash, suffix), val, ttl)
}
