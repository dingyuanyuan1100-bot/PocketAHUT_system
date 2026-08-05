package news

import (
	"context"
	"time"

	"github.com/domye/campus/storage/redis"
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
func NewNewsCacheRepo(client *redis.Client) *NewsCacheRepo {
	return &NewsCacheRepo{rc: client}
}

func (r *NewsCacheRepo) GetList(ctx context.Context, newsType string, dest any) error {
	return r.rc.GetJSONf(ctx, dest, listKeyPrefix, newsType)
}

func (r *NewsCacheRepo) SetList(ctx context.Context, newsType string, val any, ttl time.Duration) error {
	return r.rc.SetJSONf(ctx, val, ttl, listKeyPrefix, newsType)
}

// viaSuffix 按是否走 VPN 生成缓存键后缀，保证两类内容互不串扰。
func viaSuffix(viaVPN bool) string {
	if viaVPN {
		return "vpn"
	}
	return "direct"
}

func (r *NewsCacheRepo) GetArticle(ctx context.Context, urlHash string, viaVPN bool, dest any) error {
	return r.rc.GetJSONf(ctx, dest, articleKeyPrefix, urlHash, viaSuffix(viaVPN))
}

func (r *NewsCacheRepo) SetArticle(ctx context.Context, urlHash string, viaVPN bool, val any, ttl time.Duration) error {
	return r.rc.SetJSONf(ctx, val, ttl, articleKeyPrefix, urlHash, viaSuffix(viaVPN))
}
