package netutil

import (
	"fmt"
	"log"
	"net"
	"os"
	"strings"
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
			ipv4 := ipNet.IP.To4()
			if ipv4 == nil {
				continue // 跳过IPv6地址
			}
			if isPrivateIPv4(ipv4) {
				networkIps = append(networkIps, ipv4.String())
			}
		}
	}
	return networkIps
}

// 判断是否为私有IPv4地址
func isPrivateIPv4(ipv4 []byte) bool {
	switch {
	case ipv4[0] == 10:
		return true
	case ipv4[0] == 172 && ipv4[1] >= 16 && ipv4[1] <= 31:
		return true
	case ipv4[0] == 192 && ipv4[1] == 168:
		return true
	default:
		return false
	}
}

// IsRunningInContainer 检测应用程序是否在容器内运行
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
