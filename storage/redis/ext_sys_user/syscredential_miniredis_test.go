package ext_sys_user

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	goredis "github.com/go-redis/redis/v8"
	"github.com/domye/campus/storage/redis"
	"github.com/stretchr/testify/require"
)

// newTestRepo 构造基于 miniredis 的子系统凭证仓库。
func newTestRepo(t *testing.T) (*SysCredentialRepo, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	raw := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = raw.Close() })
	return NewSysCredentialRepo(redis.NewClient(raw)), mr
}

// TestSysCredentialRepo_SetGet 验证凭证键名、TTL、首次绑定时间与读取。
func TestSysCredentialRepo_SetGet(t *testing.T) {
	repo, mr := newTestRepo(t)
	ctx := context.Background()

	require.NoError(t, repo.Set(ctx, "u1", JwxtSysCode, "tok1"))

	key := "campus:sys_cred:u1"
	_, err := mr.Get(key)
	require.NoError(t, err, "凭证键应写入")
	require.Equal(t, SysCredentialExpiration, mr.TTL(key), "凭证键应带固定过期时间")

	cred, err := repo.Get(ctx, "u1", JwxtSysCode)
	require.NoError(t, err)
	require.NotNil(t, cred)
	require.Equal(t, "tok1", cred.Token)
	require.Greater(t, cred.BindTime, int64(0), "首次写入应记录绑定时间")
	require.Equal(t, cred.BindTime, cred.UpdatedAt)
}

// TestSysCredentialRepo_SetOverwrite 验证覆盖写入更新 token 但保留绑定时间。
func TestSysCredentialRepo_SetOverwrite(t *testing.T) {
	repo, _ := newTestRepo(t)
	ctx := context.Background()

	require.NoError(t, repo.Set(ctx, "u1", JwxtSysCode, "tok1"))
	first, err := repo.Get(ctx, "u1", JwxtSysCode)
	require.NoError(t, err)

	require.NoError(t, repo.Set(ctx, "u1", JwxtSysCode, "tok2"))
	second, err := repo.Get(ctx, "u1", JwxtSysCode)
	require.NoError(t, err)
	require.Equal(t, "tok2", second.Token, "覆盖应更新 token")
	require.Equal(t, first.BindTime, second.BindTime, "绑定时间不应被覆盖")
	require.GreaterOrEqual(t, second.UpdatedAt, first.UpdatedAt)
}

// TestSysCredentialRepo_GetMiss 验证未绑定系统返回 nil 而非错误。
func TestSysCredentialRepo_GetMiss(t *testing.T) {
	repo, _ := newTestRepo(t)
	ctx := context.Background()

	cred, err := repo.Get(ctx, "no-such-user", JwxtSysCode)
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

	require.NoError(t, repo.Set(ctx, "u1", JwxtSysCode, "tok1"))
	require.NoError(t, repo.Set(ctx, "u1", DormSysCode, "tok2"))

	// 删除一个系统，其余保留
	require.NoError(t, repo.Delete(ctx, "u1", JwxtSysCode))
	cred, err := repo.Get(ctx, "u1", JwxtSysCode)
	require.NoError(t, err)
	require.Nil(t, cred, "删除后该系统应 miss")
	cred, err = repo.Get(ctx, "u1", DormSysCode)
	require.NoError(t, err)
	require.NotNil(t, cred)
	require.Equal(t, "tok2", cred.Token)

	// 删除最后一个系统，整键应清除
	require.NoError(t, repo.Delete(ctx, "u1", DormSysCode))
	require.False(t, mr.Exists("campus:sys_cred:u1"), "凭证清空后键应删除")
}

// TestSysCredentialRepo_ElectricityCredential 验证电费公共凭证存取。
func TestSysCredentialRepo_ElectricityCredential(t *testing.T) {
	repo, _ := newTestRepo(t)
	ctx := context.Background()

	// 未写入时 miss 返回错误
	_, err := repo.GetElectricityCredential(ctx)
	require.Error(t, err, "未写入的电费凭证应返回错误")

	cookies := map[string]string{"sessionid": "abc", "token": "def"}
	require.NoError(t, repo.SetElectricityCredential(ctx, cookies))

	got, err := repo.GetElectricityCredential(ctx)
	require.NoError(t, err)
	require.Equal(t, cookies, got)
}
