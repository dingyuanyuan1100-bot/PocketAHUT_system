package canteen

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/domye/campus/storage/redis"
	goredis "github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/require"
)

// testDish 测试用菜品结构体，验证 JSON 序列化/反序列化往返。
type testDish struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// newTestRepo 构造基于 miniredis 的食堂缓存仓库。
func newTestRepo(t *testing.T) (*CanteenCacheRepo, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	raw := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = raw.Close() })
	return NewCanteenCacheRepo(redis.NewClient(raw)), mr
}

// assertKeyWritten 断言键已写入且带 TTL。
func assertKeyWritten(t *testing.T, mr *miniredis.Miniredis, key string, ttl time.Duration) {
	t.Helper()
	_, err := mr.Get(key)
	require.NoError(t, err, "键 %s 应已写入", key)
	got := mr.TTL(key)
	require.Greater(t, got, 0*time.Second, "键 %s 应带 TTL", key)
	require.LessOrEqual(t, got, ttl, "键 %s 的 TTL 不应超过 %s", key, ttl)
}

// TestCanteenRepo_Dishes 验证菜品缓存键名（MD5 后缀）、TTL 与往返。
func TestCanteenRepo_Dishes(t *testing.T) {
	repo, mr := newTestRepo(t)
	ctx := context.Background()
	const ttl = time.Minute

	hash := repo.ParamsHash(map[string]string{"canteen": "1", "window": "2"})
	require.NotEmpty(t, hash)
	require.NoError(t, repo.SetDishes(ctx, hash, []testDish{{ID: 1, Name: "红烧肉"}}, ttl))
	assertKeyWritten(t, mr, fmt.Sprintf(dishesKeyPrefix, hash), ttl)

	var got []testDish
	require.NoError(t, repo.GetDishes(ctx, hash, &got))
	require.Len(t, got, 1)
	require.Equal(t, "红烧肉", got[0].Name)

	// 缓存 miss
	err := repo.GetDishes(ctx, "no-such-hash", &got)
	require.Error(t, err)
	require.True(t, repo.rc.IsNil(err))
}

// TestCanteenRepo_Windows 验证窗口缓存键名与往返。
func TestCanteenRepo_Windows(t *testing.T) {
	repo, mr := newTestRepo(t)
	ctx := context.Background()
	const ttl = time.Minute

	hash := repo.ParamsHash(map[string]string{"canteen": "2"})
	require.NoError(t, repo.SetWindows(ctx, hash, []testDish{{ID: 3, Name: "面食窗口"}}, ttl))
	assertKeyWritten(t, mr, fmt.Sprintf(windowsKeyPrefix, hash), ttl)

	var got []testDish
	require.NoError(t, repo.GetWindows(ctx, hash, &got))
	require.Equal(t, "面食窗口", got[0].Name)
}

// TestCanteenRepo_Compare 验证比价缓存键名与往返。
func TestCanteenRepo_Compare(t *testing.T) {
	repo, mr := newTestRepo(t)
	ctx := context.Background()
	const ttl = time.Minute

	hash := repo.ParamsHash(map[string]string{"a": "1"})
	require.NoError(t, repo.SetCompare(ctx, hash, map[string]string{"low": "6.5"}, ttl))
	assertKeyWritten(t, mr, fmt.Sprintf(compareKeyPrefix, hash), ttl)

	var got map[string]string
	require.NoError(t, repo.GetCompare(ctx, hash, &got))
	require.Equal(t, map[string]string{"low": "6.5"}, got)
}

// TestCanteenRepo_Categories 验证固定键的分类缓存与覆盖写入。
func TestCanteenRepo_Categories(t *testing.T) {
	repo, mr := newTestRepo(t)
	ctx := context.Background()
	const ttl = time.Minute

	require.NoError(t, repo.SetCategories(ctx, []testDish{{ID: 1, Name: "荤菜"}}, ttl))
	assertKeyWritten(t, mr, categoriesKey, ttl)

	var got []testDish
	require.NoError(t, repo.GetCategories(ctx, &got))
	require.Equal(t, "荤菜", got[0].Name)

	// 覆盖写入：同键再写一份，读回应为最新值
	require.NoError(t, repo.SetCategories(ctx, []testDish{{ID: 2, Name: "素菜"}}, ttl))
	require.NoError(t, repo.GetCategories(ctx, &got))
	require.Equal(t, "素菜", got[0].Name)
}
