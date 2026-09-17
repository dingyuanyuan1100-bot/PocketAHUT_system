package dpai

import (
	"context"

	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
)

// SessionRepoInterface dpai 用户会话缓存仓库接口。
type SessionRepoInterface interface {
	// Get 读取用户会话，未命中返回 (nil, nil)。
	Get(ctx context.Context, userID string) (*dpaiDomain.Session, error)
	// Save 覆盖保存用户会话（token 可能变化，conversation_id 随之重建）。
	Save(ctx context.Context, userID string, session *dpaiDomain.Session) error
}
