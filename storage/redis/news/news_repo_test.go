package news

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/domye/campus/storage/redis"
	goredis "github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/require"
)

// testArticle 测试用新闻结构体，验证 JSON 序列化/反序列化往返。
type testArticle struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

// newTestRepo 构造基于 miniredis 的新闻缓存仓库。
func newTestRepo(t *testing.T) (*NewsCacheRepo, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	raw := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = raw.Close() })
	return NewNewsCacheRepo(redis.NewClient(raw)), mr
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

// TestNewsRepo_List 验证新闻列表缓存键名、TTL、往返与 miss。
func TestNewsRepo_List(t *testing.T) {
	repo, mr := newTestRepo(t)
	ctx := context.Background()
	const ttl = time.Minute

	require.NoError(t, repo.SetList(ctx, "notice", []testArticle{{Title: "放假通知"}}, ttl))
	assertKeyWritten(t, mr, "cache:news:list:notice", ttl)

	var got []testArticle
	require.NoError(t, repo.GetList(ctx, "notice", &got))
	require.Len(t, got, 1)
	require.Equal(t, "放假通知", got[0].Title)

	// 不同类型键互相隔离（缓存 miss）
	err := repo.GetList(ctx, "news", &got)
	require.Error(t, err)
	require.True(t, repo.rc.IsNil(err))
}

// TestNewsRepo_Article_VPNIsolation 验证文章缓存按 VPN 直连/走 VPN 隔离。
func TestNewsRepo_Article_VPNIsolation(t *testing.T) {
	repo, mr := newTestRepo(t)
	ctx := context.Background()
	const ttl = time.Minute

	require.NoError(t, repo.SetArticle(ctx, "abc", true, testArticle{Title: "VPN版"}, ttl))
	require.NoError(t, repo.SetArticle(ctx, "abc", false, testArticle{Title: "直连版"}, ttl))
	assertKeyWritten(t, mr, "cache:news:article:abc:vpn", ttl)
	assertKeyWritten(t, mr, "cache:news:article:abc:direct", ttl)

	var got testArticle
	require.NoError(t, repo.GetArticle(ctx, "abc", true, &got))
	require.Equal(t, "VPN版", got.Title, "走 VPN 应命中 vpn 后缀键")
	require.NoError(t, repo.GetArticle(ctx, "abc", false, &got))
	require.Equal(t, "直连版", got.Title, "直连应命中 direct 后缀键")
}
