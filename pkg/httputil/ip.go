package httputil

import (
	"math/rand"
	"strconv"
	"sync"
	"time"

	"github.com/go-resty/resty/v2"
)

// 并发安全的随机数生成器
var rngPool = &sync.Pool{
	New: func() any {
		return rand.New(rand.NewSource(time.Now().UnixNano()))
	},
}

// isSpecialOrPrivateIPv4 判断是否为私有/特殊 IPv4 地址（按前三个字节匹配，第四字节不影响网段判定）。
// 使用纯字节范围判断而非 netip 前缀表：RandomIPAddrV4 位于每次外呼的热路径，避免每次构造 netip.Addr 并遍历前缀。
// 覆盖 RFC 1918、回环、链路本地、CGNAT、文档段、6to4 中继、基准测试段、组播/保留段（等价于 224/3）。
//
//nolint:cyclop // 这里的复杂度等于 RFC 网段条数；改成表驱动会退化为每次外呼遍历规则，牺牲热路径性能。
func isSpecialOrPrivateIPv4(a, b, c int) bool {
	switch {
	case a == 0: // 0/8
		return true
	case a == 10: // 10/8 RFC1918
		return true
	case a == 100 && b >= 64 && b <= 127: // 100.64/10 CGNAT
		return true
	case a == 127: // 127/8 回环
		return true
	case a == 169 && b == 254: // 169.254/16 链路本地
		return true
	case a == 172 && b >= 16 && b <= 31: // 172.16/12 RFC1918
		return true
	case a == 192 && b == 0 && c == 2: // 192.0.2/24 文档段
		return true
	case a == 192 && b == 88 && c == 99: // 192.88.99/24 6to4中继
		return true
	case a == 192 && b == 168: // 192.168/16 RFC1918
		return true
	case a == 198 && b >= 18 && b <= 19: // 198.18/15 基准测试段
		return true
	case a == 198 && b == 51 && c == 100: // 198.51.100/24 文档段
		return true
	case a == 203 && b == 0 && c == 113: // 203.0.113/24 文档段
		return true
	default:
		return a >= 224 // 224/3 组播+保留（等价于 a>=224）
	}
}

// RandomIPAddrV4 生成随机公网 IPv4 地址（并发安全）
func RandomIPAddrV4() string {
	r, ok := rngPool.Get().(*rand.Rand)
	if !ok {
		r = rand.New(rand.NewSource(time.Now().UnixNano()))
	}
	defer rngPool.Put(r)

	for {
		a := r.Intn(256)
		b := r.Intn(256)
		c := r.Intn(256)
		d := r.Intn(256)

		if isSpecialOrPrivateIPv4(a, b, c) {
			continue
		}

		// ponytail: strconv.AppendInt 替代 fmt.Sprintf 省 reflect 分配
		buf := make([]byte, 0, 15) // max "255.255.255.255" = 15 bytes
		buf = strconv.AppendInt(buf, int64(a), 10)
		buf = append(buf, '.')
		buf = strconv.AppendInt(buf, int64(b), 10)
		buf = append(buf, '.')
		buf = strconv.AppendInt(buf, int64(c), 10)
		buf = append(buf, '.')
		buf = strconv.AppendInt(buf, int64(d), 10)
		return string(buf)
	}
}

// InjectForgedIPHeaders 返回注入伪造 IP 头的 resty 请求钩子。
func InjectForgedIPHeaders() resty.RequestMiddleware {
	return func(_ *resty.Client, req *resty.Request) error {
		ip := RandomIPAddrV4()
		req.SetHeaders(map[string]string{
			"X-Forwarded-For": ip,
			"X-Real-IP":       ip,
			"Remote-Addr":     ip,
		})
		return nil
	}
}
