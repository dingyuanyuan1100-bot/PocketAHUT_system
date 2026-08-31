package wise

import (
	"context"
	"fmt"
	"time"

	wiseDomain "github.com/domye/campus/internal/wise/domain"
	"github.com/domye/campus/storage/redis"
)

const (
	sessionKeyPrefix = "campus:wise:session:%s"
	portalKeyPrefix  = "campus:wise:portal:%s"
)

// SessionCacheRepo 88wise 会话缓存
type SessionCacheRepo struct {
	rc *redis.Client
}

// NewSessionCacheRepo 创建 88wise 会话缓存仓库
func NewSessionCacheRepo(client *redis.Client) *SessionCacheRepo {
	return &SessionCacheRepo{rc: client}
}

func (r *SessionCacheRepo) GetSession(ctx context.Context, tokenKey string) (*wiseDomain.Session, error) {
	var s *wiseDomain.Session
	if err := r.rc.GetJSONf(ctx, &s, sessionKeyPrefix, tokenKey); err != nil {
		if r.rc.IsNil(err) {
			return nil, nil
		}
		return nil, err
	}
	return s, nil
}

func (r *SessionCacheRepo) SetSession(ctx context.Context, tokenKey string, session *wiseDomain.Session, ttl time.Duration) error {
	return r.rc.SetJSONf(ctx, session, ttl, sessionKeyPrefix, tokenKey)
}

func (r *SessionCacheRepo) DelSession(ctx context.Context, tokenKey string) error {
	return r.rc.Del(ctx, fmt.Sprintf(sessionKeyPrefix, tokenKey))
}

func (r *SessionCacheRepo) GetPortal(ctx context.Context, tokenKey string) (string, error) {
	portal, err := r.rc.Get(ctx, fmt.Sprintf(portalKeyPrefix, tokenKey))
	if r.rc.IsNil(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return portal, nil
}

func (r *SessionCacheRepo) SetPortal(ctx context.Context, tokenKey, portalURL string, ttl time.Duration) error {
	return r.rc.Set(ctx, fmt.Sprintf(portalKeyPrefix, tokenKey), portalURL, ttl)
}
