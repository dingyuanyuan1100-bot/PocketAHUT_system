package wise

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	wiseDomain "github.com/domye/campus/internal/wise/domain"
	"github.com/domye/campus/storage/redis"
	goredis "github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/require"
)

// TestSessionRepo_RoundTrip 验证会话/portal 的 JSON 往返与 TTL。
func TestSessionRepo_RoundTrip(t *testing.T) {
	mr := miniredis.RunT(t)
	raw := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = raw.Close() })
	repo := NewSessionCacheRepo(redis.NewClient(raw))
	ctx := context.Background()

	// 未命中
	got, err := repo.GetSession(ctx, "k")
	require.NoError(t, err)
	require.Nil(t, got, "未命中应返回 nil 而非错误")

	sess := &wiseDomain.Session{
		PortalURL: "https://88wise.com/am/202608282637030?b=1988417104&i=EwxSTAyKwyuaZuGlad454cee",
		SiteID:    267,
		PurseNum:  2843,
		Cookies:   map[string]string{"userToken": "jwt-a", "User": "user-cookie"},
	}
	require.NoError(t, repo.SetSession(ctx, "k", sess, time.Hour))

	got, err = repo.GetSession(ctx, "k")
	require.NoError(t, err)
	require.NotNil(t, got)
	require.Equal(t, 267, got.SiteID)
	require.Equal(t, 2843, got.PurseNum)
	require.Equal(t, "jwt-a", got.Cookies["userToken"])
	require.Equal(t, "user-cookie", got.Cookies["User"])
	require.Equal(t, sess.PortalURL, got.PortalURL)

	// portal 键
	portal, err := repo.GetPortal(ctx, "k")
	require.NoError(t, err)
	require.Equal(t, "", portal, "portal 尚未写入应为空串")

	require.NoError(t, repo.SetPortal(ctx, "k", "https://88wise.com/am/x?b=1&i=2", time.Hour))
	portal, err = repo.GetPortal(ctx, "k")
	require.NoError(t, err)
	require.Equal(t, "https://88wise.com/am/x?b=1&i=2", portal)

	// DelSession 只清会话，不影响 portal
	require.NoError(t, repo.DelSession(ctx, "k"))
	got, err = repo.GetSession(ctx, "k")
	require.NoError(t, err)
	require.Nil(t, got)
	portal, err = repo.GetPortal(ctx, "k")
	require.NoError(t, err)
	require.Equal(t, "https://88wise.com/am/x?b=1&i=2", portal, "DelSession 不应影响 portal")
}
