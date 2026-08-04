package application

import (
	"strings"
	"sync/atomic"

	perfdb "github.com/domye/campus/storage/database/perf_metrics"
)

// bucketSeconds 由 Init() 设置，atomic 保证并发安全
var bucketSeconds int64

// Init 设置桶粒度秒数，必须在任何 BucketStart 调用前由 NewService 调用。
func Init(bucketSec int64) {
	if bucketSec <= 0 {
		bucketSec = 300
	}
	atomic.StoreInt64(&bucketSeconds, bucketSec)
}

// BucketStart 计算桶对齐时间戳
func BucketStart(ts int64) int64 {
	bs := atomic.LoadInt64(&bucketSeconds)
	if bs <= 0 {
		bs = 300
	}
	return ts - (ts % bs)
}

// ResolveModule 从请求路径中提取模块名：/api/{module}/... → module
func ResolveModule(path string) string {
	if !strings.HasPrefix(path, "/api/") {
		return ""
	}
	trimmed := strings.TrimPrefix(path, "/api/")
	parts := strings.SplitN(trimmed, "/", 2)
	if len(parts) > 0 && parts[0] != "" {
		return parts[0]
	}
	return ""
}

// IsPathMonitored 检查路径是否应该被采集
func IsPathMonitored(path string, monitoredPaths []perfdb.MonitoredPath) bool {
	if len(monitoredPaths) == 0 {
		return true
	}
	for _, mp := range monitoredPaths {
		if !mp.Enabled {
			continue
		}
		if matchPath(path, mp.Path) {
			return true
		}
	}
	return false
}

// ShouldSkipPath 检查是否应该跳过采集
func ShouldSkipPath(path string) bool {
	return path == "/" ||
		strings.HasPrefix(path, "/docs") ||
		strings.HasPrefix(path, "/admin") ||
		strings.HasPrefix(path, "/assets") ||
		strings.HasPrefix(path, "/api/perf-metrics") ||
		path == "/status" // 监控页面自身，避免自递归
}

// matchPath 检查 path 是否匹配 pattern（支持通配符 *）
func matchPath(path, pattern string) bool {
	if pattern == "*" {
		return true
	}
	if strings.HasSuffix(pattern, "/*") {
		prefix := strings.TrimSuffix(pattern, "/*")
		return strings.HasPrefix(path, prefix)
	}
	if strings.HasSuffix(pattern, "/**") {
		prefix := strings.TrimSuffix(pattern, "/**")
		return strings.HasPrefix(path, prefix)
	}
	return path == pattern
}

// isVisible 检查路径是否在受控列表中可见
func isVisible(name string, monitoredPaths []perfdb.MonitoredPath) bool {
	if len(monitoredPaths) == 0 {
		return true
	}
	for _, mp := range monitoredPaths {
		if !mp.Visible {
			continue
		}
		if matchPath(name, mp.Path) {
			return true
		}
	}
	return false
}

// calcRate 计算百分比成功率/错误率；total<=0 时返回 0，避免除零。
func calcRate(part, total int64) float64 {
	if total <= 0 {
		return 0
	}
	return float64(part) / float64(total) * 100
}

// avg 整数平均；count<=0 时返回 0，避免除零。
func avg(sum, count int64) int64 {
	if count <= 0 {
		return 0
	}
	return sum / count
}
