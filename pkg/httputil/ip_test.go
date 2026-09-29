package httputil

import (
	"fmt"
	"testing"
)

// TestIsSpecialOrPrivateIPv4 覆盖私有/特殊网段边界，保证前缀列表重构前后行为等价。
func TestIsSpecialOrPrivateIPv4(t *testing.T) {
	tests := []struct {
		name string
		a, b int
		c    int
		want bool
	}{
		// RFC 1918 私网
		{"10/8 起点", 10, 0, 0, true},
		{"10/8 内部", 10, 255, 255, true},
		{"11.0.0.0 不属私网", 11, 0, 0, false},
		{"192.168/16", 192, 168, 1, true},
		{"172.16 起点", 172, 16, 0, true},
		{"172.31 终点", 172, 31, 255, true},
		{"172.15 不属私网", 172, 15, 255, false},
		{"172.32 不属私网", 172, 32, 0, false},

		// CGNAT 100.64/10
		{"100.64 起点", 100, 64, 0, true},
		{"100.127 终点", 100, 127, 255, true},
		{"100.63 不属CGNAT", 100, 63, 255, false},
		{"100.128 不属CGNAT", 100, 128, 0, false},

		// 链路本地 169.254/16
		{"169.254/16", 169, 254, 1, true},

		// 回环 127/8
		{"127/8", 127, 0, 1, true},

		// 0/8
		{"0/8", 0, 1, 2, true},

		// 文档段 TEST-NET
		{"192.0.2/24", 192, 0, 2, true},
		{"198.51.100/24", 198, 51, 100, true},
		{"203.0.113/24", 203, 0, 113, true},

		// 6to4 中继 192.88.99/24
		{"192.88.99/24", 192, 88, 99, true},

		// 基准测试段 198.18/15
		{"198.18 起点", 198, 18, 0, true},
		{"198.19 终点", 198, 19, 255, true},
		{"198.17 不属基准段", 198, 17, 255, false},
		{"198.20 不属基准段", 198, 20, 0, false},

		// 组播/保留 224/3（等价于 a>=224）
		{"224.0.0.0", 224, 0, 0, true},
		{"239.255.255.255", 239, 255, 255, true},
		{"240.0.0.0", 240, 0, 0, true},
		{"255.255.255.255", 255, 255, 255, true},

		// 正常公网段
		{"8.8.8.8", 8, 8, 8, false},
		{"114.114.114.114", 114, 114, 114, false},
		{"223.255.255.255", 223, 255, 255, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isSpecialOrPrivateIPv4(tt.a, tt.b, tt.c); got != tt.want {
				t.Errorf("isSpecialOrPrivateIPv4(%d,%d,%d) = %v, want %v", tt.a, tt.b, tt.c, got, tt.want)
			}
		})
	}
}

// TestRandomIPAddrV4 保证生成的 IP 均为合法公网 IPv4（不命中私有/特殊段）。
func TestRandomIPAddrV4(t *testing.T) {
	for i := 0; i < 1000; i++ {
		var a, b, c, d int
		if _, err := fmt.Sscanf(randomIPAddrV4(), "%d.%d.%d.%d", &a, &b, &c, &d); err != nil {
			t.Fatalf("解析生成的 IP 失败: %v", err)
		}
		if isSpecialOrPrivateIPv4(a, b, c) {
			t.Fatalf("randomIPAddrV4 生成了私有/特殊 IP: %d.%d.%d.%d", a, b, c, d)
		}
	}
}
