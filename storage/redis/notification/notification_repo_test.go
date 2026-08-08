package notification

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	goredis "github.com/go-redis/redis/v8"
	"github.com/domye/campus/storage/redis"
	"github.com/stretchr/testify/require"
)

// testNotification 测试用通知结构体，验证 JSON 序列化/反序列化往返。
type testNotification struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

// newTestRepo 构造基于 miniredis 的通知缓存仓库。
func newTestRepo(t *testing.T) (*NotificationCacheRepo, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	raw := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = raw.Close() })
	return NewNotificationCacheRepo(redis.NewClient(raw)), mr
}

// TestNotificationRepo_Latest 验证最新通知缓存键名、TTL、往返、覆盖与删除。
func TestNotificationRepo_Latest(t *testing.T) {
	repo, mr := newTestRepo(t)
	ctx := context.Background()
	const ttl = time.Minute

	// 缓存 miss
	var got testNotification
	err := repo.GetLatest(ctx, &got)
	require.Error(t, err)
	require.True(t, repo.rc.IsNil(err))

	require.NoError(t, repo.SetLatest(ctx, testNotification{ID: 1, Title: "公告1"}, ttl))
	_, err = mr.Get(latestKey)
	require.NoError(t, err, "最新通知键应已写入")
	gotTTL := mr.TTL(latestKey)
	require.Greater(t, gotTTL, 0*time.Second, "最新通知键应带 TTL")
	require.LessOrEqual(t, gotTTL, ttl)

	require.NoError(t, repo.GetLatest(ctx, &got))
	require.Equal(t, testNotification{ID: 1, Title: "公告1"}, got)

	// 覆盖写入：同键再写一份，读回应为最新值
	require.NoError(t, repo.SetLatest(ctx, testNotification{ID: 2, Title: "公告2"}, ttl))
	require.NoError(t, repo.GetLatest(ctx, &got))
	require.Equal(t, testNotification{ID: 2, Title: "公告2"}, got)

	// 删除后 miss
	require.NoError(t, repo.DelLatest(ctx))
	require.False(t, mr.Exists(latestKey), "删除后键应不存在")
	err = repo.GetLatest(ctx, &got)
	require.Error(t, err)
	require.True(t, repo.rc.IsNil(err))
}
