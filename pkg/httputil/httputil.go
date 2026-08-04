// Package httputil 提供 HTTP 客户端和静态文件服务的实用工具。
package httputil

import (
	"bytes"
	"compress/gzip"
	"embed"
	"fmt"
	"io"
	"io/fs"
	"math/rand"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gin-contrib/static"
	"github.com/go-resty/resty/v2"
)

const (
	DefaultHTTPTimeout   = 30 * time.Second
	DefaultRetryCount    = 2
	DefaultRetryWaitTime = 500 * time.Millisecond
)

// 并发安全的随机数生成器
var rngPool = &sync.Pool{
	New: func() any {
		return rand.New(rand.NewSource(time.Now().UnixNano()))
	},
}

// privateOrSpecialPrefixes 私有/特殊 IPv4 网段（RFC 1918、回环、链路本地、CGNAT、
// 文档段与保留段等）。生成随机公网 IP 时用于拒绝命中这些网段的候选值。
// 设计原因：统一用前缀集合表达全部规则，避免分散的手写分支与数据表重复维护。
var privateOrSpecialPrefixes = []netip.Prefix{
	mustPrefix("0.0.0.0/8"),
	mustPrefix("10.0.0.0/8"),
	mustPrefix("100.64.0.0/10"),
	mustPrefix("127.0.0.0/8"),
	mustPrefix("169.254.0.0/16"),
	mustPrefix("172.16.0.0/12"),
	mustPrefix("192.0.2.0/24"),
	mustPrefix("192.88.99.0/24"),
	mustPrefix("192.168.0.0/16"),
	mustPrefix("198.18.0.0/15"),
	mustPrefix("198.51.100.0/24"),
	mustPrefix("203.0.113.0/24"),
	mustPrefix("224.0.0.0/3"), // 224/4 组播 + 240/4 保留（等价于 a>=224）
}

func mustPrefix(s string) netip.Prefix {
	p, err := netip.ParsePrefix(s)
	if err != nil {
		panic("invalid special IP prefix: " + s)
	}
	return p
}

// isSpecialOrPrivateIPv4 判断是否为私有/特殊 IPv4 地址（按前三个字节匹配，第四字节不影响网段判定）
func isSpecialOrPrivateIPv4(a, b, c int) bool {
	addr := netip.AddrFrom4([4]byte{byte(a), byte(b), byte(c), 0})
	for _, p := range privateOrSpecialPrefixes {
		if p.Contains(addr) {
			return true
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

// SetCookies 将 cookie map 批量设置到 resty.Request 上
func SetCookies(req *resty.Request, cookies map[string]string) {
	for name, value := range cookies {
		req.SetCookie(&http.Cookie{Name: name, Value: value})
	}
}

// NewRestyClient 创建统一配置的 resty 客户端：超时、重试、transport、代理。
func NewRestyClient(baseURL string, transport *http.Transport, proxyURL string, headers map[string]string) *resty.Client {
	client := resty.New().
		SetBaseURL(baseURL).
		SetTimeout(DefaultHTTPTimeout).
		SetRetryCount(DefaultRetryCount).
		SetRetryWaitTime(DefaultRetryWaitTime)
	if transport != nil {
		client.SetTransport(transport)
	}
	if len(headers) > 0 {
		client.SetHeaders(headers)
	}
	return SetProxyFromEnv(client, proxyURL)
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

// CompressedEmbedFS 从嵌入的 .gz 文件构建内存文件系统，启动时解压所有文件。
type CompressedEmbedFS struct {
	files map[string][]fileEntry
}

type fileEntry struct {
	data []byte
	mode fs.FileMode
}

// NewCompressedEmbedFS 从文件系统中读取所有 .gz 文件，
// 解压后构建为内存文件系统。非 .gz 文件直接透传。
func NewCompressedEmbedFS(compressed fs.FS, prefix string) (*CompressedEmbedFS, error) {
	files := make(map[string][]fileEntry)

	err := fs.WalkDir(compressed, prefix, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		// 计算相对于 prefix 的路径
		relPath := strings.TrimPrefix(path, prefix)
		if relPath == "" {
			return nil
		}
		relPath = "/" + strings.TrimLeft(relPath, "/")

		info, err := d.Info()
		if err != nil {
			return fmt.Errorf("stat %s: %w", path, err)
		}

		raw, err := fs.ReadFile(compressed, path)
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}

		if strings.HasSuffix(path, ".gz") {
			// 解压 .gz 文件，去掉 .gz 后缀作为最终路径
			reader, err := gzip.NewReader(bytes.NewReader(raw))
			if err != nil {
				return fmt.Errorf("decompress %s: %w", path, err)
			}
			decompressed, err := io.ReadAll(reader)
			reader.Close()
			if err != nil {
				return fmt.Errorf("read decompressed %s: %w", path, err)
			}
			relPath = strings.TrimSuffix(relPath, ".gz")
			files[relPath] = append(files[relPath], fileEntry{data: decompressed, mode: info.Mode()})
		} else {
			// 非 .gz 文件直接透传
			files[relPath] = append(files[relPath], fileEntry{data: raw, mode: info.Mode()})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk compressed dir %s: %w", prefix, err)
	}

	return &CompressedEmbedFS{files: files}, nil
}

// Exists 实现 static.ServeFileSystem 接口。
func (cfs *CompressedEmbedFS) Exists(prefix string, path string) bool {
	_, ok := cfs.files[path]
	return ok
}

// Open 实现 http.FileSystem 接口。
func (cfs *CompressedEmbedFS) Open(name string) (http.File, error) {
	if name == "/" {
		return nil, os.ErrNotExist
	}
	entries, ok := cfs.files[name]
	if !ok {
		return nil, os.ErrNotExist
	}
	e := entries[0]
	return &compressedFile{
		name:    filepath.Base(name),
		content: e.data,
		size:    int64(len(e.data)),
		reader:  bytes.NewReader(e.data),
	}, nil
}

// GetIndexPage 从内存文件系统中读取 index.html 内容。
func (cfs *CompressedEmbedFS) GetIndexPage() []byte {
	entries, ok := cfs.files["/index.html"]
	if !ok || len(entries) == 0 {
		return nil
	}
	return entries[0].data
}

// compressedFile 实现 http.File 接口。
// 每次 Open 都会创建独立的 bytes.Reader，因此同一实例不会被并发访问。
type compressedFile struct {
	name    string
	content []byte
	size    int64
	reader  *bytes.Reader
}

func (cf *compressedFile) Stat() (fs.FileInfo, error) {
	return &compressedFileInfo{name: cf.name, size: cf.size}, nil
}

func (cf *compressedFile) Read(p []byte) (n int, err error) {
	return cf.reader.Read(p)
}

func (cf *compressedFile) Close() error { return nil }

func (cf *compressedFile) Seek(offset int64, whence int) (int64, error) {
	return cf.reader.Seek(offset, whence)
}

func (cf *compressedFile) Readdir(count int) ([]fs.FileInfo, error) {
	return nil, os.ErrInvalid
}

// compressedFileInfo 实现 fs.FileInfo 接口。
type compressedFileInfo struct {
	name string
	size int64
}

func (fi *compressedFileInfo) Name() string       { return fi.name }
func (fi *compressedFileInfo) Size() int64        { return fi.size }
func (fi *compressedFileInfo) Mode() fs.FileMode  { return 0o444 }
func (fi *compressedFileInfo) ModTime() time.Time { return time.Time{} }
func (fi *compressedFileInfo) IsDir() bool        { return false }
func (fi *compressedFileInfo) Sys() any           { return nil }
