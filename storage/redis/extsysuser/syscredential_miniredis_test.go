package extsysuser

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/domye/campus/storage/redis"
	goredis "github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/require"
)

// newTestRepo 构造基于 miniredis 的子系统凭证仓库。
func newTestRepo(t *testing.T) (*SysCredentialRepo, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	raw := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = raw.Close() })
	return NewSysCredentialRepo(redis.NewClient(raw), ""), mr
}

// TestSysCredentialRepo_GetFailsWhenDecryptionFails 密钥不匹配时必须上抛错误。
// 回归：解密失败被 `err == nil` 吞掉，密文（base64 blob）原样当 token 返回给业务层，
// 拿去当上游凭证用，全量请求失败且无法定位。
func TestSysCredentialRepo_GetFailsWhenDecryptionFails(t *testing.T) {
	mr := miniredis.RunT(t)
	raw := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = raw.Close() })
	rc := redis.NewClient(raw)
	ctx := context.Background()

	writer := NewSysCredentialRepo(rc, "key-a")
	reader := NewSysCredentialRepo(rc, "key-b")
	require.NoError(t, writer.Set(ctx, "u1", "jwxt", "secret-token"))

	cred, err := reader.Get(ctx, "u1", "jwxt")
	require.Error(t, err, "解密失败必须返回错误，不得把密文当凭证返回")
	require.Nil(t, cred)
}

// TestSysCredentialRepo_SetGet 验证凭证键名、TTL、首次绑定时间与读取。
func TestSysCredentialRepo_SetGet(t *testing.T) {
	repo, mr := newTestRepo(t)
	ctx := context.Background()

	require.NoError(t, repo.Set(ctx, "u1", "jwxt", "tok1"))

	key := "campus:sys_cred:u1"
	_, err := mr.Get(key)
	require.NoError(t, err, "凭证键应写入")
	require.Equal(t, SysCredentialExpiration, mr.TTL(key), "凭证键应带固定过期时间")

	cred, err := repo.Get(ctx, "u1", "jwxt")
	require.NoError(t, err)
	require.NotNil(t, cred)
	require.Equal(t, "tok1", cred.Token)
	require.Greater(t, cred.UpdatedAt, int64(0), "写入应记录更新时间")
}

// TestSysCredentialRepo_SetOverwrite 验证覆盖写入更新 token 与更新时间。
func TestSysCredentialRepo_SetOverwrite(t *testing.T) {
	repo, _ := newTestRepo(t)
	ctx := context.Background()

	require.NoError(t, repo.Set(ctx, "u1", "jwxt", "tok1"))
	first, err := repo.Get(ctx, "u1", "jwxt")
	require.NoError(t, err)

	require.NoError(t, repo.Set(ctx, "u1", "jwxt", "tok2"))
	second, err := repo.Get(ctx, "u1", "jwxt")
	require.NoError(t, err)
	require.Equal(t, "tok2", second.Token, "覆盖应更新 token")
	require.GreaterOrEqual(t, second.UpdatedAt, first.UpdatedAt)
}

// TestSysCredentialRepo_GetMiss 验证未绑定系统返回 nil 而非错误。
func TestSysCredentialRepo_GetMiss(t *testing.T) {
	repo, _ := newTestRepo(t)
	ctx := context.Background()

	cred, err := repo.Get(ctx, "no-such-user", "jwxt")
	require.NoError(t, err, "缓存 miss 不应返回错误")
	require.Nil(t, cred)

	all, err := repo.All(ctx, "no-such-user")
	require.NoError(t, err)
	require.Empty(t, all, "缓存 miss 应返回空映射")
}

// TestSysCredentialRepo_Delete 验证删除单个系统凭证、保留其他系统、清空后删除键。
func TestSysCredentialRepo_Delete(t *testing.T) {
	repo, mr := newTestRepo(t)
	ctx := context.Background()

	require.NoError(t, repo.Set(ctx, "u1", "jwxt", "tok1"))
	require.NoError(t, repo.Set(ctx, "u1", "dorm", "tok2"))

	// 删除一个系统，其余保留
	require.NoError(t, repo.Delete(ctx, "u1", "jwxt"))
	cred, err := repo.Get(ctx, "u1", "jwxt")
	require.NoError(t, err)
	require.Nil(t, cred, "删除后该系统应 miss")
	cred, err = repo.Get(ctx, "u1", "dorm")
	require.NoError(t, err)
	require.NotNil(t, cred)
	require.Equal(t, "tok2", cred.Token)

	// 删除最后一个系统，整键应清除
	require.NoError(t, repo.Delete(ctx, "u1", "dorm"))
	require.False(t, mr.Exists("campus:sys_cred:u1"), "凭证清空后键应删除")
}
