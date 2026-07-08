package common

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func disableRedisForCommonTest(t *testing.T) {
	t.Helper()
	oldEnabled := RedisEnabled
	oldRDB := RDB
	RedisEnabled = false
	RDB = nil
	t.Cleanup(func() {
		RedisEnabled = oldEnabled
		RDB = oldRDB
	})
}

func TestRedisOperationsReturnErrorWhenDisabled(t *testing.T) {
	disableRedisForCommonTest(t)
	ctx := context.Background()

	_, err := RedisGet(ctx, "key")
	require.Error(t, err)

	require.Error(t, RedisSet(ctx, "key", "value", time.Minute))
	require.Error(t, RedisDel(ctx, "key"))

	var dest map[string]string
	require.Error(t, RedisGetJSON(ctx, "key", &dest))
	require.Error(t, RedisSetJSON(ctx, "key", map[string]string{"a": "b"}, time.Minute))
}

func TestRedisSetJSONReturnsMarshalErrorBeforeWriting(t *testing.T) {
	disableRedisForCommonTest(t)

	err := RedisSetJSON(context.Background(), "key", func() {}, time.Minute)

	require.Error(t, err)
}

func TestCacheKeyBuilders(t *testing.T) {
	require.Equal(t, "cache:jwxt:daily:42:2026-07-05", CacheKeyJwxtDaily("42", "2026-07-05"))
	require.Equal(t, "cache:jwxt:weekly:42:2026-W27", CacheKeyJwxtWeekly("42", "2026-W27"))
	require.Equal(t, "cache:jwxt:exam:42:2025-2026-2", CacheKeyJwxtExam("42", "2025-2026-2"))
	require.Equal(t, "cache:jwxt:training:42", CacheKeyJwxtTrainingPlan("42"))
	require.Equal(t, "cache:jwxt:textbook:42:2025-2026-2", CacheKeyJwxtTextbook("42", "2025-2026-2"))
	require.Equal(t, "cache:jwxt:ranking:42", CacheKeyJwxtRankingProof("42"))
	require.Equal(t, "cache:canteen:dishes:campus=1", CacheKeyCanteenDishes("campus=1"))
	require.Equal(t, "cache:canteen:compare:a=b", CacheKeyCanteenCompare("a=b"))
	require.Equal(t, "cache:canteen:windows:canteen=2", CacheKeyCanteenWindows("canteen=2"))
	require.Equal(t, "cache:canteen:categories", CacheKeyCanteenCategories())
	require.Equal(t, "cache:notification:latest", CacheKeyNotificationLatest())
	require.Equal(t, "cache:news:list:academic", CacheKeyNewsList("academic"))
	require.Equal(t, "cache:news:article:abc:direct", CacheKeyNewsArticle("abc", false))
	require.Equal(t, "cache:news:article:abc:vpn", CacheKeyNewsArticle("abc", true))
}

func TestCacheKeyIsStableAndIncludesPrefix(t *testing.T) {
	type cacheParams struct {
		UserID string `json:"user_id"`
		Page   int    `json:"page"`
	}

	key1 := CacheKey("news:list", cacheParams{UserID: "42", Page: 1})
	key2 := CacheKey("news:list", cacheParams{UserID: "42", Page: 1})
	key3 := CacheKey("news:list", cacheParams{UserID: "42", Page: 2})
	key4 := CacheKey("news:article", cacheParams{UserID: "42", Page: 1})

	require.Equal(t, key1, key2)
	require.Regexp(t, `^news:list:[a-f0-9]{32}$`, key1)
	require.NotEqual(t, key1, key3)
	require.NotEqual(t, key1, key4)
}

func TestCacheGetJSONReturnsFalseWhenRedisDisabled(t *testing.T) {
	disableRedisForCommonTest(t)
	dest := map[string]string{"kept": "value"}

	ok := CacheGetJSON(context.Background(), "cache:key", &dest)

	require.False(t, ok)
	require.Equal(t, map[string]string{"kept": "value"}, dest)
}

func TestCacheSetJSONReturnsWhenRedisDisabled(t *testing.T) {
	disableRedisForCommonTest(t)

	require.NotPanics(t, func() {
		CacheSetJSON(context.Background(), "cache:key", map[string]string{"v": "1"}, time.Minute)
	})
}

func TestAddRandomTimeShiftStaysWithinBounds(t *testing.T) {
	min := 10 * time.Second
	max := 20 * time.Second

	for range 20 {
		got := AddRandomTimeShift(min, max)
		require.GreaterOrEqual(t, got, min)
		require.LessOrEqual(t, got, max)
	}

	require.Equal(t, 5*time.Second, AddRandomTimeShift(5*time.Second, 5*time.Second))

	swapped := AddRandomTimeShift(max, min)
	require.GreaterOrEqual(t, swapped, min)
	require.LessOrEqual(t, swapped, max)
}
