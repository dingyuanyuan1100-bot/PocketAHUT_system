package wise

import (
	"context"
	"fmt"
	"time"

	wiseDomain "github.com/domye/campus/internal/wise/domain"
	"github.com/domye/campus/storage/redis"
)

const (
	sessionKeyPrefix = "campus:sys_cred:wise:token:%s"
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

func (r *SessionCacheRepo) GetSession(ctx context.Context, sessionKey string) (*wiseDomain.Session, error) {
	var s *wiseDomain.Session
	if err := r.rc.GetJSONf(ctx, &s, sessionKeyPrefix, sessionKey); err != nil {
		if r.rc.IsNil(err) {
			return nil, nil
		}
		return nil, err
	}
	return s, nil
}

func (r *SessionCacheRepo) SetSession(ctx context.Context, sessionKey string, session *wiseDomain.Session, ttl time.Duration) error {
	return r.rc.SetJSONf(ctx, session, ttl, sessionKeyPrefix, sessionKey)
}

func (r *SessionCacheRepo) DelSession(ctx context.Context, sessionKey string) error {
	return r.rc.Del(ctx, fmt.Sprintf(sessionKeyPrefix, sessionKey))
}

func (r *SessionCacheRepo) GetPortal(ctx context.Context, sessionKey string) (string, error) {
	portal, err := r.rc.Get(ctx, fmt.Sprintf(portalKeyPrefix, sessionKey))
	if r.rc.IsNil(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return portal, nil
}

func (r *SessionCacheRepo) SetPortal(ctx context.Context, sessionKey, portalURL string, ttl time.Duration) error {
	return r.rc.Set(ctx, fmt.Sprintf(portalKeyPrefix, sessionKey), portalURL, ttl)
}
