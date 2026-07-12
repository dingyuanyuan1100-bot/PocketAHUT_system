package news

import (
	"context"
	"fmt"
	"time"

	"github.com/domye/campus/storage/redis"
	goredis "github.com/go-redis/redis/v8"
)

const (
	listKeyPrefix    = "cache:news:list:%s"
	articleKeyPrefix = "cache:news:article:%s:%s"
)

// NewsCacheRepo 新闻缓存操作
type NewsCacheRepo struct {
	rc *redis.Client
}

// NewNewsCacheRepo 创建新闻缓存仓库
func NewNewsCacheRepo(client *goredis.Client) *NewsCacheRepo {
	return &NewsCacheRepo{rc: redis.NewClient(client)}
}

func (r *NewsCacheRepo) GetList(ctx context.Context, newsType string, dest any) error {
	return r.rc.GetJSON(ctx, fmt.Sprintf(listKeyPrefix, newsType), dest)
}

func (r *NewsCacheRepo) SetList(ctx context.Context, newsType string, val any, ttl time.Duration) error {
	return r.rc.SetJSON(ctx, fmt.Sprintf(listKeyPrefix, newsType), val, ttl)
}

func (r *NewsCacheRepo) GetArticle(ctx context.Context, urlHash string, viaVPN bool, dest any) error {
	suffix := "direct"
	if viaVPN {
		suffix = "vpn"
	}
	return r.rc.GetJSON(ctx, fmt.Sprintf(articleKeyPrefix, urlHash, suffix), dest)
}

func (r *NewsCacheRepo) SetArticle(ctx context.Context, urlHash string, viaVPN bool, val any, ttl time.Duration) error {
	suffix := "direct"
	if viaVPN {
		suffix = "vpn"
	}
	return r.rc.SetJSON(ctx, fmt.Sprintf(articleKeyPrefix, urlHash, suffix), val, ttl)
}
