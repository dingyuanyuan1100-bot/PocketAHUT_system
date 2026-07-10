package common

import (
	"fmt"
	"log"
	"math/rand"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

func GetNetworkIps() []string {
	var networkIps []string
	ips, err := net.InterfaceAddrs()
	if err != nil {
		log.Println(err)
		return networkIps
	}

	for _, a := range ips {
		if ipNet, ok := a.(*net.IPNet); ok && !ipNet.IP.IsLoopback() {
			if ipNet.IP.To4() != nil {
				ip := ipNet.IP.String()
				// Include common private network ranges
				if strings.HasPrefix(ip, "10.") ||
					strings.HasPrefix(ip, "172.") ||
					strings.HasPrefix(ip, "192.168.") {
					networkIps = append(networkIps, ip)
				}
			}
		}
	}
	return networkIps
}

//IsRunningInContainer 检测应用程序是否在容器内运行
func IsRunningInContainer() bool {
	//方法 1：检查 .dockerenv 文件（Docker 容器）
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return true
	}

	// Method 2: Check cgroup for container indicators
	if data, err := os.ReadFile("/proc/1/cgroup"); err == nil {
		content := string(data)
		if strings.Contains(content, "docker") ||
			strings.Contains(content, "containerd") ||
			strings.Contains(content, "kubepods") ||
			strings.Contains(content, "/lxc/") {
			return true
		}
	}

	//方法三：检查容器运行时常用的环境变量
	containerEnvVars := []string{
		"KUBERNETES_SERVICE_HOST",
		"DOCKER_CONTAINER",
		"container",
	}

	for _, envVar := range containerEnvVars {
		if os.Getenv(envVar) != "" {
			return true
		}
	}

	// 方法4：检查init进程是否不是传统的init
	if data, err := os.ReadFile("/proc/1/comm"); err == nil {
		comm := strings.TrimSpace(string(data))
		// I在 n 个容器中，进程 1 通常不是“init”或“systemd”
		if comm != "init" && comm != "systemd" {
			// 附加检查：是否是常见的容器入口点
			if strings.Contains(comm, "docker") ||
				strings.Contains(comm, "containerd") ||
				strings.Contains(comm, "runc") {
				return true
			}
		}
	}

	return false
}

func GetTimeString() string {
	now := time.Now().UTC()
	return fmt.Sprintf("%s%d", now.Format("20060102150405"), now.UnixNano()%1e9)
}

// TodayZero 返回今天 00:00:00 的本地时间，用于日期边界比较。
func TodayZero() time.Time {
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
}

// GetCurrentSemester 获取当前学期，格式如 "2024-2025-1"
// 9月~次年2月 → 秋季学期 year-(year+1)-1
// 3月~8月     → 春季学期 (year-1)-year-2
func GetCurrentSemester() string {
	year, month, _ := time.Now().Date()

	// 3月~8月：春季学期
	if month >= 3 && month <= 8 {
		return fmt.Sprintf("%d-%d-2", year-1, year)
	}

	// 9月~12月：秋季学期
	if month >= 9 {
		return fmt.Sprintf("%d-%d-1", year, year+1)
	}

	// 1月~2月：延续上一年的秋季学期
	return fmt.Sprintf("%d-%d-1", year-1, year)
}

// 并发安全的随机数生成器
var rngPool = &sync.Pool{
	New: func() any {
		return rand.New(rand.NewSource(time.Now().UnixNano()))
	},
}

// AddRandomTimeShift 在 [min, max] 范围内产生随机偏移，用于缓存 TTL 抖动防雪崩
// safe for concurrent calls
func AddRandomTimeShift(min, max time.Duration) time.Duration {
	if min > max {
		min, max = max, min
	}
	rangeDur := max - min
	if rangeDur == 0 {
		return min
	}
	r := rngPool.Get().(*rand.Rand)
	defer rngPool.Put(r)
	return min + time.Duration(r.Int63n(int64(rangeDur)+1))
}

// RandomIPAddrV4 生成随机公网 IPv4 地址（并发安全）
func RandomIPAddrV4() string {
	r := rngPool.Get().(*rand.Rand)
	defer rngPool.Put(r)

	for {
		a := r.Intn(256)
		b := r.Intn(256)
		c := r.Intn(256)
		d := r.Intn(256)

		if isSpecialOrPrivateIPv4(a, b, c) {
			continue
		}

		return fmt.Sprintf("%d.%d.%d.%d", a, b, c, d)
	}
}

// ipPrefix 定义私有网段前缀匹配规则
// n 表示需要匹配的前缀字节数（1-3），a/b/c 为对应字节值
type ipPrefix struct {
	n   int
	a, b, c int
}

var privatePrefixes = []ipPrefix{
	{1, 0, 0, 0},        // 0.0.0.0/8
	{1, 10, 0, 0},       // 10.0.0.0/8
	{1, 127, 0, 0},      // 127.0.0.0/8
	{2, 100, 64, 0},     // 100.64.0.0/10 (CGNAT)
	{2, 169, 254, 0},    // 169.254.0.0/16
	{2, 172, 16, 0},     // 172.16.0.0/12 (实际范围 172.16-31)
	{2, 192, 0, 0},      // 192.0.0.0/24
	{3, 192, 0, 2},      // 192.0.2.0/24 (TEST-NET-1)
	{2, 192, 88, 99},    // 192.88.99.0/24
	{2, 192, 168, 0},    // 192.168.0.0/16
	{2, 198, 18, 0},     // 198.18.0.0/15
	{3, 198, 51, 100},   // 198.51.100.0/24 (TEST-NET-2)
	{3, 203, 0, 113},    // 203.0.113.0/24 (TEST-NET-3)
}

// isSpecialOrPrivateIPv4 判断是否为私有/特殊 IPv4 地址
// 使用查表 + 范围匹配替代长串 if-else，圈复杂度 O(1)
func isSpecialOrPrivateIPv4(a, b, c int) bool {
	// 组播/保留地址
	if a >= 224 {
		return true
	}

	// 特殊 172.16-31 范围
	if a == 172 && b >= 16 && b <= 31 {
		return true
	}

	// 特殊 100.64-127 范围 (CGNAT)
	if a == 100 && b >= 64 && b <= 127 {
		return true
	}

	// 特殊 198.18-19 范围
	if a == 198 && (b == 18 || b == 19) {
		return true
	}

	// 查表匹配精确前缀
	for _, p := range privatePrefixes {
		switch p.n {
		case 1:
			if a == p.a {
				return true
			}
		case 2:
			if a == p.a && b == p.b {
				return true
			}
		case 3:
			if a == p.a && b == p.b && c == p.c {
				return true
			}
		}
	}

	return false
}
