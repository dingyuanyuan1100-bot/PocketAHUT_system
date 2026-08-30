package wise

import (
	"context"
	"fmt"
	"time"

	"github.com/domye/campus/storage/redis"
)

const sessionKeyPrefix = "campus:wise:session:%s"

// SessionCacheRepo 88wise 会话缓存
type SessionCacheRepo struct {
	rc *redis.Client
}

// NewSessionCacheRepo 创建 88wise 会话缓存仓库
func NewSessionCacheRepo(client *redis.Client) *SessionCacheRepo {
	return &SessionCacheRepo{rc: client}
}

func (r *SessionCacheRepo) GetSession(ctx context.Context, tokenKey string) (map[string]string, error) {
	var cookies map[string]string
	if err := r.rc.GetJSONf(ctx, &cookies, sessionKeyPrefix, tokenKey); err != nil {
		if r.rc.IsNil(err) {
			return nil, nil
		}
		return nil, err
	}
	return cookies, nil
}

func (r *SessionCacheRepo) SetSession(ctx context.Context, tokenKey string, cookies map[string]string, ttl time.Duration) error {
	return r.rc.SetJSONf(ctx, cookies, ttl, sessionKeyPrefix, tokenKey)
}

func (r *SessionCacheRepo) DelSession(ctx context.Context, tokenKey string) error {
	return r.rc.Del(ctx, fmt.Sprintf(sessionKeyPrefix, tokenKey))
}
