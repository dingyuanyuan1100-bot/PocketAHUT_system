package service

import (
	"context"
	"testing"
	"time"

	"github.com/domye/campus/common"
	"github.com/stretchr/testify/require"
)

func TestCacheKeyIsStableAndIncludesPrefix(t *testing.T) {
	type cacheParams struct {
		UserID string `json:"user_id"`
		Page   int    `json:"page"`
	}

	key1 := cacheKey("news:list", cacheParams{UserID: "42", Page: 1})
	key2 := cacheKey("news:list", cacheParams{UserID: "42", Page: 1})
	key3 := cacheKey("news:list", cacheParams{UserID: "42", Page: 2})
	key4 := cacheKey("news:article", cacheParams{UserID: "42", Page: 1})

	require.Equal(t, key1, key2)
	require.Regexp(t, `^news:list:[a-f0-9]{32}$`, key1)
	require.NotEqual(t, key1, key3)
	require.NotEqual(t, key1, key4)
}

func TestCacheGetJSONReturnsFalseWhenRedisDisabled(t *testing.T) {
	originalEnabled := common.RedisEnabled
	originalRDB := common.RDB
	t.Cleanup(func() {
		common.RedisEnabled = originalEnabled
		common.RDB = originalRDB
	})

	common.RedisEnabled = false
	common.RDB = nil
	dest := map[string]string{"kept": "value"}

	ok := cacheGetJSON(context.Background(), "cache:key", &dest)

	require.False(t, ok)
	require.Equal(t, map[string]string{"kept": "value"}, dest)
}

func TestCacheSetJSONReturnsWhenRedisDisabled(t *testing.T) {
	originalEnabled := common.RedisEnabled
	originalRDB := common.RDB
	t.Cleanup(func() {
		common.RedisEnabled = originalEnabled
		common.RDB = originalRDB
	})

	common.RedisEnabled = false
	common.RDB = nil

	require.NotPanics(t, func() {
		cacheSetJSON(context.Background(), "cache:key", map[string]string{"v": "1"}, time.Minute)
	})
}
