package dpai

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
	"github.com/domye/campus/storage/redis"
	goredis "github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/require"
)

// newTestRepo 构造基于 miniredis 的 dpai 会话仓库。
func newTestRepo(t *testing.T) (*SessionRepo, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	raw := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = raw.Close() })
	return NewSessionRepo(redis.NewClient(raw)), mr
}

// TestSessionRepo_SaveGet 验证键名、TTL 与读写往返。
func TestSessionRepo_SaveGet(t *testing.T) {
	repo, mr := newTestRepo(t)
	ctx := context.Background()

	require.NoError(t, repo.Save(ctx, "u1", &dpaiDomain.Session{Token: "tok", ConversationID: "conv"}))

	key := "campus:dpai:session:u1"
	_, err := mr.Get(key)
	require.NoError(t, err, "会话键应写入")
	require.Equal(t, SessionExpiration, mr.TTL(key))

	session, err := repo.Get(ctx, "u1")
	require.NoError(t, err)
	require.NotNil(t, session)
	require.Equal(t, "tok", session.Token)
	require.Equal(t, "conv", session.ConversationID)
}

// TestSessionRepo_GetMiss 未写入时返回 nil 而非错误。
func TestSessionRepo_GetMiss(t *testing.T) {
	repo, _ := newTestRepo(t)

	session, err := repo.Get(context.Background(), "u404")

	require.NoError(t, err)
	require.Nil(t, session)
}

// TestSessionRepo_SaveOverwrites 覆盖保存使用户拿到新 token 与会话。
func TestSessionRepo_SaveOverwrites(t *testing.T) {
	repo, _ := newTestRepo(t)
	ctx := context.Background()

	require.NoError(t, repo.Save(ctx, "u1", &dpaiDomain.Session{Token: "old", ConversationID: "c1"}))
	require.NoError(t, repo.Save(ctx, "u1", &dpaiDomain.Session{Token: "new", ConversationID: "c2"}))

	session, err := repo.Get(ctx, "u1")
	require.NoError(t, err)
	require.Equal(t, "new", session.Token)
	require.Equal(t, "c2", session.ConversationID)
}
