// Package httputil 提供 HTTP 客户端和静态文件服务的实用工具。
package httputil

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"io/fs"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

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

// isSpecialOrPrivateIPv4 判断是否为私有/特殊 IPv4 地址（按前三个字节匹配，第四字节不影响网段判定）。
// 使用纯字节范围判断而非 netip 前缀表：RandomIPAddrV4 位于每次外呼的热路径，避免每次构造 netip.Addr 并遍历前缀。
// 覆盖 RFC 1918、回环、链路本地、CGNAT、文档段、6to4 中继、基准测试段、组播/保留段（等价于 224/3）。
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

// InjectForgedIpHeaders 返回注入伪造 IP 头的 resty 请求钩子。
func InjectForgedIpHeaders() resty.RequestMiddleware {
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

// SetCookies 将 cookie map 批量设置到 resty.Request 上
func SetCookies(req *resty.Request, cookies map[string]string) {
	for name, value := range cookies {
		req.SetCookie(&http.Cookie{Name: name, Value: value})
	}
}

// automaticTransportRetryCondition restricts implicit transport retries to
// read-only HTTP methods. Resty v2 retries operation errors by default whenever
// RetryCount > 0, regardless of method; without this condition an already
// applied POST can be replayed after the connection drops before its response is
// observed. Mutating or semantically ambiguous requests must opt in explicitly.
func automaticTransportRetryCondition(resp *resty.Response, err error) bool {
	if err == nil || resp == nil || resp.Request == nil {
		return false
	}
	switch strings.ToUpper(resp.Request.Method) {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	default:
		return false
	}
}

// ConfigureSafeTransportRetries enables bounded automatic retry while replacing
// Resty's method-agnostic operation-error retry with a read-only policy.
func ConfigureSafeTransportRetries(client *resty.Client) *resty.Client {
	return client.
		SetRetryCount(DefaultRetryCount).
		SetRetryWaitTime(DefaultRetryWaitTime).
		AddRetryCondition(automaticTransportRetryCondition)
}

// AllowExplicitTransportRetry marks one request as safe to repeat even when its
// HTTP verb is not read-only (for example, a provider's POST-shaped query). The
// caller owns the semantic proof that repeating the request cannot duplicate an
// external effect.
func AllowExplicitTransportRetry(req *resty.Request) *resty.Request {
	return req.AddRetryCondition(func(_ *resty.Response, err error) bool {
		return err != nil
	})
}

// NewRestyClient 创建统一配置的 resty 客户端：超时、受限重试、transport、代理。
func NewRestyClient(baseURL string, transport *http.Transport, proxyURL string, headers map[string]string) *resty.Client {
	client := resty.New().
		SetBaseURL(baseURL).
		SetTimeout(DefaultHTTPTimeout)
	ConfigureSafeTransportRetries(client)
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

// PaginateSlice 对内存切片分页，返回总数与当前页切片。
// 页号越界时返回空切片（非 nil），确保 JSON 序列化为 [] 而非 null。
func PaginateSlice[T any](all []T, page, size int) (total int, rows []T) {
	total = len(all)
	start := (page - 1) * size
	if start >= total {
		return total, []T{}
	}
	end := min(start+size, total)
	return total, all[start:end]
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
