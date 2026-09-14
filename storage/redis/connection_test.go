package redis

import (
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/require"
)

// TestConnectRedisKeepsIdlePoolFloor 连接池需保留常驻空闲连接：
// 空闲期上游回收连接后，首个请求不应同步重建连接。
func TestConnectRedisKeepsIdlePoolFloor(t *testing.T) {
	mr := miniredis.RunT(t)

	client, err := connectRedis("redis://"+mr.Addr()+"/0", 10, false)
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })

	opt := client.Options()
	require.Equal(t, 10, opt.PoolSize)
	require.Equal(t, 5, opt.MinIdleConns, "池大小的一半，且不超过上限")
}

// TestConnectRedisCapsIdlePoolFloor 大池取值受上限约束。
func TestConnectRedisCapsIdlePoolFloor(t *testing.T) {
	mr := miniredis.RunT(t)

	client, err := connectRedis("redis://"+mr.Addr()+"/0", 200, false)
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })

	require.Equal(t, maxIdleConnsFloor, client.Options().MinIdleConns)
}

// TestConnectRedisRejectsEmptyConnString 空连接串直接报错，不做默认兜底。
func TestConnectRedisRejectsEmptyConnString(t *testing.T) {
	_, err := connectRedis("", 10, false)
	require.Error(t, err)
}
