package application

import (
	"testing"

	perfdb "github.com/domye/campus/storage/database/perf_metrics"
	"github.com/stretchr/testify/require"
)

func TestBucketStart(t *testing.T) {
	Init(300) // 5min 粒度

	// 对齐到 300 秒边界
	require.Equal(t, int64(0), BucketStart(0))
	require.Equal(t, int64(0), BucketStart(299))
	require.Equal(t, int64(300), BucketStart(300))
	require.Equal(t, int64(300), BucketStart(599))
	require.Equal(t, int64(1742800000-1742800000%300), BucketStart(1742800000))

	// 0 粒度退化为 300
	Init(0)
	require.Equal(t, int64(0), BucketStart(0))
	require.Equal(t, int64(0), BucketStart(299))
	require.Equal(t, int64(300), BucketStart(300))
}



func TestResolveModule(t *testing.T) {
	tests := []struct {
		path     string
		expected string
	}{
		{"/api/canteen/menu", "canteen"},
		{"/api/user/profile", "user"},
		{"/api/campusmap/places", "campusmap"},
		{"/api/dorm/bind", "dorm"},
		{"/api/perf-metrics/summary", "perf-metrics"},
		{"/not-api/something", ""},
		{"/api/", ""},
		{"/api", ""},
		{"/", ""},
		{"", ""},
	}
	for _, tc := range tests {
		require.Equal(t, tc.expected, ResolveModule(tc.path), "ResolveModule(%q)", tc.path)
	}
}

func TestMatchPath(t *testing.T) {
	// 精确匹配
	require.True(t, matchPath("/api/canteen/menu", "/api/canteen/menu"))
	require.False(t, matchPath("/api/canteen/menu", "/api/canteen/other"))

	// 通配符 *
	require.True(t, matchPath("/api/canteen/menu", "*"))
	require.True(t, matchPath("/api/canteen/menu", "/api/canteen/*"))
	require.True(t, matchPath("/api/canteen/menu/sub", "/api/canteen/*"))
	require.False(t, matchPath("/api/dorm/bind", "/api/canteen/*"))

	// 通配符 **
	require.True(t, matchPath("/api/canteen/menu", "/api/canteen/**"))
	require.True(t, matchPath("/api/canteen/menu/sub", "/api/canteen/**"))
	require.True(t, matchPath("/api/canteen/deep/nested/path", "/api/canteen/**"))
	require.False(t, matchPath("/api/dorm/bind", "/api/canteen/**"))
}

func TestShouldSkipPath(t *testing.T) {
	// 应跳过（跳过自身监控、静态资源、健康检查）
	require.True(t, ShouldSkipPath("/"))
	require.True(t, ShouldSkipPath("/docs"))
	require.True(t, ShouldSkipPath("/docs/api"))
	require.True(t, ShouldSkipPath("/admin"))
	require.True(t, ShouldSkipPath("/admin/paths"))
	require.True(t, ShouldSkipPath("/assets/style.css"))
	require.True(t, ShouldSkipPath("/assets/js/app.js"))
	require.True(t, ShouldSkipPath("/api/perf-metrics/summary"))
	require.True(t, ShouldSkipPath("/api/perf-metrics/detail"))
	require.True(t, ShouldSkipPath("/api/perf-metrics/hourly"))
	require.True(t, ShouldSkipPath("/status"))

	// 不应跳过
	require.False(t, ShouldSkipPath("/api/canteen/menu"))
	require.False(t, ShouldSkipPath("/api/user/profile"))
	require.False(t, ShouldSkipPath("/api/dorm/bind"))
	require.False(t, ShouldSkipPath("/api/campusmap/places"))
}

func TestIsPathMonitored(t *testing.T) {
	// 空列表 → 全部采集
	require.True(t, IsPathMonitored("/api/canteen/menu", nil))
	require.True(t, IsPathMonitored("/api/canteen/menu", []perfdb.MonitoredPath{}))

	paths := []perfdb.MonitoredPath{
		{Path: "/api/canteen/*", Enabled: true},
		{Path: "/api/user/*", Enabled: false},
	}

	// 匹配已启用的
	require.True(t, IsPathMonitored("/api/canteen/menu", paths))
	require.False(t, IsPathMonitored("/api/user/profile", paths))
	require.False(t, IsPathMonitored("/api/dorm/bind", paths))
}

func TestIsVisible(t *testing.T) {
	// 空列表 → 全部可见
	require.True(t, isVisible("/api/canteen/menu", nil))
	require.True(t, isVisible("/api/canteen/menu", []perfdb.MonitoredPath{}))

	paths := []perfdb.MonitoredPath{
		{Path: "/api/canteen/*", Visible: true},
		{Path: "/api/dorm/*", Visible: false},
	}

	require.True(t, isVisible("/api/canteen/menu", paths))
	require.False(t, isVisible("/api/dorm/bind", paths))
	require.False(t, isVisible("/api/user/profile", paths))
}
