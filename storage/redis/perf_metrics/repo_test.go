package perfmetricsredis

import (
	"context"
	"fmt"
	"testing"

	"github.com/alicebob/miniredis/v2"
	goredis "github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/require"
)

// TestSyncPendingSetKeepsAllRefsAcrossBatches 验证分批提交不丢引用：
// 引用数超过单批上限时，所有桶都必须进入 pending 集合。
func TestSyncPendingSetKeepsAllRefsAcrossBatches(t *testing.T) {
	mr := miniredis.RunT(t)
	client := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	repo := NewRepo(client)

	ctx := context.Background()
	total := syncPendingBatch + 3
	for i := 0; i < total; i++ {
		key := fmt.Sprintf("perf:path:/api/%d:%d", i, 1700000000)
		require.NoError(t, client.HSet(ctx, key, "req", 1).Err())
	}

	require.NoError(t, repo.SyncPendingSet(ctx))

	members, err := repo.GetPendingMembers(ctx)
	require.NoError(t, err)
	require.Len(t, members, total, "分批提交后引用不得丢失")
}

// TestRemovePendingUsesSharedKey 验证待 flush 集合的读写共用同一 key。
func TestRemovePendingUsesSharedKey(t *testing.T) {
	mr := miniredis.RunT(t)
	client := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	repo := NewRepo(client)

	ctx := context.Background()
	require.NoError(t, repo.SyncPendingSet(ctx))
	require.NoError(t, client.SAdd(ctx, pendingSetKey, pendingRef("path", "/api/x", 1700000000)).Err())

	require.NoError(t, repo.RemovePending(ctx, "path", "/api/x", 1700000000))

	members, err := client.SMembers(ctx, pendingSetKey).Result()
	require.NoError(t, err)
	require.Empty(t, members)
}
