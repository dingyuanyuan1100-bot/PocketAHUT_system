// Package httputil 提供 HTTP 客户端和静态文件服务的实用工具。
package httputil

import (
	"embed"
	"fmt"
	"io/fs"
	"math/rand"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gin-contrib/static"
	"github.com/go-resty/resty/v2"
)

const (
	DefaultHTTPTimeout   = 10 * time.Second
	DefaultRetryCount    = 2
	DefaultRetryWaitTime = 500 * time.Millisecond
)

// 并发安全的随机数生成器
var rngPool = &sync.Pool{
	New: func() any {
		return rand.New(rand.NewSource(time.Now().UnixNano()))
	},
}

// ipPrefix 定义私有网段前缀匹配规则
type ipPrefix struct {
	n   int
	a, b, c int
}

var privatePrefixes = []ipPrefix{
	{1, 0, 0, 0},
	{1, 10, 0, 0},
	{1, 127, 0, 0},
	{2, 100, 64, 0},
	{2, 169, 254, 0},
	{2, 172, 16, 0},
	{3, 192, 0, 2},
	{2, 192, 88, 99},
	{2, 192, 168, 0},
	{2, 198, 18, 0},
	{3, 198, 51, 100},
	{3, 203, 0, 113},
}

// isSpecialOrPrivateIPv4 判断是否为私有/特殊 IPv4 地址
func isSpecialOrPrivateIPv4(a, b, c int) bool {
	if a >= 224 {
		return true
	}
	if a == 172 && b >= 16 && b <= 31 {
		return true
	}
	if a == 100 && b >= 64 && b <= 127 {
		return true
	}
	if a == 198 && (b == 18 || b == 19) {
		return true
	}
	for _, p := range privatePrefixes {
		switch p.n {
		case 1:
			if a == p.a { return true }
		case 2:
			if a == p.a && b == p.b { return true }
		case 3:
			if a == p.a && b == p.b && c == p.c { return true }
		}
	}
	return false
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

// InjectForgedIpHeaders 注入伪造的 IP 头
func InjectForgedIpHeaders(c *resty.Client, req *resty.Request) error {
	ip := RandomIPAddrV4()
	req.SetHeaders(map[string]string{
		"X-Forwarded-For": ip,
		"X-Real-IP":       ip,
		"Remote-Addr":     ip,
	})
	return nil
}

// SetProxyFromEnv 根据代理设置代理。
// 若 proxyURL 为空，则从环境变量 CLIENT_HTTP_PROXY 读取。
func SetProxyFromEnv(c *resty.Client, proxyURL string) *resty.Client {
	if proxyURL == "" {
		proxyURL = os.Getenv("CLIENT_HTTP_PROXY")
	}
	if proxyURL != "" {
		c.SetProxy(proxyURL)
	}
	return c
}

// embedFileSystem 嵌入文件系统适配器
type embedFileSystem struct {
	http.FileSystem
}

func (e *embedFileSystem) Exists(prefix string, path string) bool {
	_, err := e.Open(path)
	return err == nil
}

func (e *embedFileSystem) Open(name string) (http.File, error) {
	if name == "/" {
		return nil, os.ErrNotExist
	}
	return e.FileSystem.Open(name)
}

// EmbedFolder 创建嵌入目录的静态文件系统
func EmbedFolder(fsEmbed embed.FS, targetPath string) static.ServeFileSystem {
	efs, err := fs.Sub(fsEmbed, targetPath)
	if err != nil {
		panic(err)
	}
	return &embedFileSystem{
		FileSystem: http.FS(efs),
	}
}
