package dpai

import (
	"context"
	"fmt"
	"time"

	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
	"github.com/domye/campus/storage/redis"
)

// SessionExpiration 会话缓存时长。上游 token 由 Django 签名带有效期，过早失效由
// 401 重认证自愈，这里取与其余 sys_cred 一致的 7 天上界。
const SessionExpiration = 7 * 24 * time.Hour

const sessionKeyPrefix = "campus:dpai:session:"

func sessionKey(userID string) string {
	return fmt.Sprintf("%s%s", sessionKeyPrefix, userID)
}

// SessionRepo dpai 会话缓存仓库。
type SessionRepo struct {
	rc *redis.Client
}

// NewSessionRepo 创建 dpai 会话缓存仓库。
func NewSessionRepo(client *redis.Client) *SessionRepo {
	return &SessionRepo{rc: client}
}

func (r *SessionRepo) Get(ctx context.Context, userID string) (*dpaiDomain.Session, error) {
	var session dpaiDomain.Session
	if err := r.rc.GetJSON(ctx, sessionKey(userID), &session); err != nil {
		if r.rc.IsNil(err) {
			return nil, nil
		}
		return nil, err
	}
	return &session, nil
}

func (r *SessionRepo) Save(ctx context.Context, userID string, session *dpaiDomain.Session) error {
	return r.rc.SetJSON(ctx, sessionKey(userID), session, SessionExpiration)
}
