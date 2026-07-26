package campusmap

import (
	"context"
	"fmt"
	"time"

	"github.com/domye/campus/storage/redis"
)

// ---------- 缓存键前缀 ----------

const (
	CacheKeyBootstrap = "cache:campusmap:bootstrap"
	CacheKeyPlaces    = "cache:campusmap:places"
	CacheKeyPlace     = "cache:campusmap:place"
	CacheKeyTrending  = "cache:campusmap:trending"
)

const (
	bootstrapKey    = CacheKeyBootstrap
	placesKeyPrefix = CacheKeyPlaces + ":%s"
	placeKeyPrefix  = CacheKeyPlace + ":%d"
	trendingPrefix  = CacheKeyTrending + ":%d"
)

// Repo 校园地图缓存仓库
type Repo struct {
	rc *redis.Client
}

func NewRepo(rc *redis.Client) *Repo {
	return &Repo{rc: rc}
}

// ---------- Bootstrap 缓存 ----------

func (r *Repo) SetBootstrap(ctx context.Context, data any, ttl time.Duration) error {
	return r.rc.SetJSON(ctx, bootstrapKey, data, ttl)
}

func (r *Repo) GetBootstrap(ctx context.Context, dest any) error {
	return r.rc.GetJSON(ctx, bootstrapKey, dest)
}

// ---------- ListPlaces 缓存 ----------

func (r *Repo) SetPlaces(ctx context.Context, paramsHash string, data any, ttl time.Duration) error {
	key := fmt.Sprintf(placesKeyPrefix, paramsHash)
	return r.rc.SetJSON(ctx, key, data, ttl)
}

func (r *Repo) GetPlaces(ctx context.Context, paramsHash string, dest any) error {
	key := fmt.Sprintf(placesKeyPrefix, paramsHash)
	return r.rc.GetJSON(ctx, key, dest)
}

// ---------- 单地点缓存 ----------

func (r *Repo) SetPlace(ctx context.Context, id int, data any, ttl time.Duration) error {
	key := fmt.Sprintf(placeKeyPrefix, id)
	return r.rc.SetJSON(ctx, key, data, ttl)
}

func (r *Repo) GetPlace(ctx context.Context, id int, dest any) error {
	key := fmt.Sprintf(placeKeyPrefix, id)
	return r.rc.GetJSON(ctx, key, dest)
}

// ---------- 热门列表缓存 ----------

func (r *Repo) SetTrending(ctx context.Context, campusID int, data any, ttl time.Duration) error {
	key := fmt.Sprintf(trendingPrefix, campusID)
	return r.rc.SetJSON(ctx, key, data, ttl)
}

func (r *Repo) GetTrending(ctx context.Context, campusID int, dest any) error {
	key := fmt.Sprintf(trendingPrefix, campusID)
	return r.rc.GetJSON(ctx, key, dest)
}

// ---------- 缓存失效 ----------

func (r *Repo) InvalidateByPrefix(ctx context.Context, prefix string) error {
	return r.rc.DelByPrefix(ctx, prefix)
}
