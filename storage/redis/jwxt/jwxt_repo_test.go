package jwxt

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/domye/campus/storage/redis"
	goredis "github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/require"
)

// testExam 测试用成绩结构体，验证 JSON 序列化/反序列化往返。
type testExam struct {
	Course string `json:"course"`
	Score  string `json:"score"`
}

// newTestRepo 构造基于 miniredis 的教务缓存仓库。
func newTestRepo(t *testing.T) (*JwxtCacheRepo, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	raw := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = raw.Close() })
	return NewJwxtCacheRepo(redis.NewClient(raw)), mr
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

// TestJwxtRepo_Exam 验证成绩缓存键名（userID+semester）、TTL、往返与 miss。
func TestJwxtRepo_Exam(t *testing.T) {
	repo, mr := newTestRepo(t)
	ctx := context.Background()
	const ttl = time.Minute

	require.NoError(t, repo.SetExam(ctx, "u1", "2025-1", []testExam{{Course: "高数", Score: "95"}}, ttl))
	key := "cache:jwxt:exam:u1:2025-1"
	assertKeyWritten(t, mr, key, ttl)

	var got []testExam
	require.NoError(t, repo.GetExam(ctx, "u1", "2025-1", &got))
	require.Len(t, got, 1)
	require.Equal(t, "高数", got[0].Course)

	// 不同用户/学期键互相隔离（缓存 miss）
	err := repo.GetExam(ctx, "u2", "2025-1", &got)
	require.Error(t, err)
	require.True(t, repo.rc.IsNil(err))
}

// TestJwxtRepo_TrainingPlan 验证培养方案缓存键名与往返。
func TestJwxtRepo_TrainingPlan(t *testing.T) {
	repo, mr := newTestRepo(t)
	ctx := context.Background()
	const ttl = time.Minute

	require.NoError(t, repo.SetTrainingPlan(ctx, "u1", map[string]string{"plan": "P1"}, ttl))
	assertKeyWritten(t, mr, "cache:jwxt:training:u1", ttl)

	var got map[string]string
	require.NoError(t, repo.GetTrainingPlan(ctx, "u1", &got))
	require.Equal(t, map[string]string{"plan": "P1"}, got)
}

// TestJwxtRepo_Textbook 验证教材缓存键名与往返。
func TestJwxtRepo_Textbook(t *testing.T) {
	repo, mr := newTestRepo(t)
	ctx := context.Background()
	const ttl = time.Minute

	require.NoError(t, repo.SetTextbook(ctx, "u1", "2025-1", []testExam{{Course: "高数", Score: "教材A"}}, ttl))
	assertKeyWritten(t, mr, "cache:jwxt:textbook:u1:2025-1", ttl)

	var got []testExam
	require.NoError(t, repo.GetTextbook(ctx, "u1", "2025-1", &got))
	require.Equal(t, "教材A", got[0].Score)
}

// TestJwxtRepo_RankingProof 验证成绩排名证明缓存键名与覆盖写入。
func TestJwxtRepo_RankingProof(t *testing.T) {
	repo, mr := newTestRepo(t)
	ctx := context.Background()
	const ttl = time.Minute

	require.NoError(t, repo.SetRankingProof(ctx, "u1", map[string]string{"rank": "5"}, ttl))
	assertKeyWritten(t, mr, "cache:jwxt:ranking:u1", ttl)

	// 覆盖写入：同键再写一份，读回应为最新值
	require.NoError(t, repo.SetRankingProof(ctx, "u1", map[string]string{"rank": "3"}, ttl))
	var got map[string]string
	require.NoError(t, repo.GetRankingProof(ctx, "u1", &got))
	require.Equal(t, map[string]string{"rank": "3"}, got)
}
