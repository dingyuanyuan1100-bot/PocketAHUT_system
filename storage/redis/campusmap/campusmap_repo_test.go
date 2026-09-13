package campusmap

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/domye/campus/storage/redis"
	goredis "github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/require"
)

// testPlace 测试用地点结构体，验证 JSON 序列化/反序列化往返。
type testPlace struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// newTestRepo 构造基于 miniredis 的缓存仓库，返回仓库与内存 Redis 实例。
func newTestRepo(t *testing.T) (*Repo, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	raw := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = raw.Close() })
	return NewRepo(redis.NewClient(raw)), mr
}

// assertKeyWritten 断言键已写入且带 TTL（剩余时间不超过传入上限）。
func assertKeyWritten(t *testing.T, mr *miniredis.Miniredis, key string, ttl time.Duration) {
	t.Helper()
	_, err := mr.Get(key)
	require.NoError(t, err, "键 %s 应已写入", key)
	got := mr.TTL(key)
	require.Greater(t, got, 0*time.Second, "键 %s 应带 TTL", key)
	require.LessOrEqual(t, got, ttl, "键 %s 的 TTL 不应超过 %s", key, ttl)
}

// TestCampusmapRepo_Bootstrap 验证 bootstrap 键名、TTL、JSON 往返、miss。
func TestCampusmapRepo_Bootstrap(t *testing.T) {
	repo, mr := newTestRepo(t)
	ctx := context.Background()
	const ttl = time.Minute

	data := testPlace{ID: 1, Name: "主校区"}
	require.NoError(t, repo.SetBootstrap(ctx, data, ttl))
	assertKeyWritten(t, mr, bootstrapKey, ttl)

	var got testPlace
	require.NoError(t, repo.GetBootstrap(ctx, &got))
	require.Equal(t, data, got)

	// 覆盖写入：再写一份不同数据，读回应为最新值
	require.NoError(t, repo.SetBootstrap(ctx, testPlace{ID: 2, Name: "分校区"}, ttl))
	require.NoError(t, repo.GetBootstrap(ctx, &got))
	require.Equal(t, testPlace{ID: 2, Name: "分校区"}, got)

	// 缓存 miss：删除后 Get 返回错误且为 redis.Nil
	require.True(t, mr.Del(bootstrapKey))
	err := repo.GetBootstrap(ctx, &got)
	require.Error(t, err)
	require.True(t, repo.rc.IsNil(err), "miss 应返回 redis.Nil")
}

// TestCampusmapRepo_Places 验证带参数 hash 后缀的键名与往返。
func TestCampusmapRepo_Places(t *testing.T) {
	repo, mr := newTestRepo(t)
	ctx := context.Background()
	const ttl = time.Minute

	require.NoError(t, repo.SetPlaces(ctx, "hash-1", []testPlace{{ID: 1, Name: "图书馆"}}, ttl))
	assertKeyWritten(t, mr, "cache:campusmap:places:hash-1", ttl)

	var got []testPlace
	require.NoError(t, repo.GetPlaces(ctx, "hash-1", &got))
	require.Len(t, got, 1)
	require.Equal(t, "图书馆", got[0].Name)

	// 不同 hash 键互相隔离
	err := repo.GetPlaces(ctx, "hash-2", &got)
	require.Error(t, err)
	require.True(t, repo.rc.IsNil(err))
}

// TestCampusmapRepo_PlaceAndTrending 验证整型后缀键名与往返。
func TestCampusmapRepo_PlaceAndTrending(t *testing.T) {
	repo, mr := newTestRepo(t)
	ctx := context.Background()
	const ttl = time.Minute

	require.NoError(t, repo.SetPlace(ctx, 42, testPlace{ID: 42, Name: "食堂"}, ttl))
	assertKeyWritten(t, mr, "cache:campusmap:place:42", ttl)
	var p testPlace
	require.NoError(t, repo.GetPlace(ctx, 42, &p))
	require.Equal(t, "食堂", p.Name)

	require.NoError(t, repo.SetTrending(ctx, 7, []testPlace{{ID: 9, Name: "热门"}}, ttl))
	assertKeyWritten(t, mr, "cache:campusmap:trending:7", ttl)
	var tr []testPlace
	require.NoError(t, repo.GetTrending(ctx, 7, &tr))
	require.Len(t, tr, 1)
	require.Equal(t, "热门", tr[0].Name)
}

// TestCampusmapRepo_InvalidateByPrefix 验证按前缀批量失效，不误删其他前缀。
func TestCampusmapRepo_InvalidateByPrefix(t *testing.T) {
	repo, mr := newTestRepo(t)
	ctx := context.Background()
	const ttl = time.Minute

	require.NoError(t, repo.SetBootstrap(ctx, testPlace{ID: 1}, ttl))
	require.NoError(t, repo.SetPlaces(ctx, "h", []testPlace{{ID: 2}}, ttl))
	require.NoError(t, mr.Set("cache:other:keep", "x"))
	require.NoError(t, repo.InvalidateByPrefix(ctx, CacheKeyBootstrap))

	_, err := mr.Get(bootstrapKey)
	require.Error(t, err, "bootstrap 键应被清除")
	_, err = mr.Get("cache:campusmap:places:h")
	require.NoError(t, err, "非目标前缀不应被清除")
	_, err = mr.Get("cache:other:keep")
	require.NoError(t, err, "其他域键不应被清除")
}
