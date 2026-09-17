package middleware

import (
	"bytes"
	"compress/gzip"
	"net/http"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
)

// gzipMinSize 低于该字节数的响应不压缩：压缩开销大于收益。
const gzipMinSize = 1024

// gzipSkippedContentTypes 已压缩/二进制内容类型，二次压缩无收益且浪费 CPU。
// text/event-stream 属流式响应：压缩引入的缓冲会扣住分块，破坏逐块送达语义。
var gzipSkippedContentTypes = []string{
	"image/", "video/", "audio/",
	"application/zip", "application/gzip", "application/pdf",
	"application/octet-stream", "font/",
	"text/event-stream",
}

// isGzipSkippableType 判断响应 Content-Type 是否需要跳过压缩。
func isGzipSkippableType(contentType string) bool {
	ct := strings.ToLower(contentType)
	for _, p := range gzipSkippedContentTypes {
		if strings.HasPrefix(ct, p) {
			return true
		}
	}
	return false
}

// isStaticAssetPath 判断是否为前端构建产物路径（构建时已压缩/混淆，二次压缩收益低）。
func isStaticAssetPath(path string) bool {
	return strings.HasPrefix(path, "/assets/") || strings.HasPrefix(path, "/status/assets/")
}

// gzip 池：复用 gzip.Writer 和 bytes.Buffer，减少每请求内存分配。
func newGzipWriter() *gzipWriter {
	return &gzipWriter{gz: gzip.NewWriter(nil)}
}

var gzipWriterPool = sync.Pool{
	New: func() any {
		return newGzipWriter()
	},
}

// gzipWriter 惰性 gzip 写入器：
// 响应小于 gzipMinSize 时透传（不压缩），超过阈值才启动压缩，避免小响应无谓压缩开销。
// 调用方需要持有请求生命周期：中间件通过 defer putGzipWriter 收尾。
type gzipWriter struct {
	gin.ResponseWriter
	gz          *gzip.Writer
	buf         bytes.Buffer
	compressing bool
	skipped     bool
	size        int
}

// reset 重置状态，供 sync.Pool 复用。
func (g *gzipWriter) reset(w gin.ResponseWriter) {
	g.ResponseWriter = w
	g.compressing = false
	g.skipped = false
	g.size = 0
	g.buf.Reset()
	g.gz.Reset(nil)
}

// enableCompression 启动压缩：设置 Content-Encoding 并移除 Content-Length
// （压缩后长度变化，保留旧值会导致客户端按错误长度解析失败）。
func (g *gzipWriter) enableCompression() {
	g.Header().Set("Content-Encoding", "gzip")
	g.Header().Del("Content-Length")
	g.gz.Reset(g.ResponseWriter)
	g.compressing = true
}

// writeBuffered 按当前模式写出已缓冲内容。
func (g *gzipWriter) writeBuffered() error {
	if g.buf.Len() == 0 {
		return nil
	}
	if g.compressing {
		if _, err := g.gz.Write(g.buf.Bytes()); err != nil {
			return err
		}
	} else {
		if _, err := g.ResponseWriter.Write(g.buf.Bytes()); err != nil {
			return err
		}
	}
	g.buf.Reset()
	return nil
}

func (g *gzipWriter) Write(data []byte) (int, error) {
	// 首次写前检查 Content-Type（兼容 handler 先 Write、gin 自动 WriteHeader 的调用顺序）
	if !g.compressing && isGzipSkippableType(g.Header().Get("Content-Type")) {
		g.skipped = true
		g.Header().Del("Content-Encoding")
		if err := g.writeBuffered(); err != nil {
			return 0, err
		}
	}
	if g.skipped {
		return g.ResponseWriter.Write(data)
	}
	if !g.compressing {
		if g.size+len(data) < gzipMinSize {
			g.size += len(data)
			_, _ = g.buf.Write(data)
			return len(data), nil
		}
		g.enableCompression()
		if err := g.writeBuffered(); err != nil {
			return 0, err
		}
	}
	return g.gz.Write(data)
}

// WriteString 与 Write 同路径压缩，避免绕过 gzip 流导致响应体部分未压缩。
func (g *gzipWriter) WriteString(s string) (int, error) {
	return g.Write([]byte(s))
}

// Unwrap 暴露被包装的 ResponseWriter，供 http.ResponseController 穿透到真实 writer
// （流式响应需要按请求清除 http.Server.WriteTimeout）。
func (g *gzipWriter) Unwrap() http.ResponseWriter {
	return g.ResponseWriter
}

func (g *gzipWriter) WriteHeader(code int) {
	// 二进制/已压缩类型直接透传（不压缩）。
	if !g.compressing && isGzipSkippableType(g.Header().Get("Content-Type")) {
		g.skipped = true
		g.Header().Del("Content-Encoding")
	}
	g.ResponseWriter.WriteHeader(code)
	// 边缘场景：先 Write 缓冲、WriteHeader 时才决定跳过，需把缓冲内容透传出去。
	if g.skipped {
		_ = g.writeBuffered()
	}
}

// Flush 立即冲刷：Flush 的语义就是「已写内容立刻送达」，因此未压缩时必须把缓冲一并写出。
// 一旦发生 Flush 就锁定透传：已送出的明文与随后的 gzip 流混在一起客户端无法解析。
func (g *gzipWriter) Flush() {
	if g.compressing {
		_ = g.gz.Flush()
	} else {
		g.skipped = true
		g.Header().Del("Content-Encoding")
		// writeBuffered 在未压缩时直接写底层；缓冲已清空，Close 不再重复写。
		_ = g.writeBuffered()
	}
	if f, ok := g.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Close 收尾：未压缩路径直接透传缓冲；压缩路径结束 gzip 流（写 trailer）。
func (g *gzipWriter) Close() error {
	if g.skipped {
		return nil
	}
	if !g.compressing {
		return g.writeBuffered()
	}
	return g.gz.Close()
}

// Gzip 响应压缩中间件。
// 对客户端 Accept-Encoding 包含 gzip 的请求进行响应压缩；
// 小响应（<gzipMinSize）、二进制/已压缩类型、前端构建产物自动跳过。
func Gzip() gin.HandlerFunc {
	return func(c *gin.Context) {
		acceptEncoding := c.GetHeader("Accept-Encoding")
		if !strings.Contains(acceptEncoding, "gzip") {
			c.Next()
			return
		}
		// 前端静态资源由构建产物提供，跳过避免二次压缩。
		if isStaticAssetPath(c.Request.URL.Path) {
			c.Next()
			return
		}

		c.Header("Vary", "Accept-Encoding")

		gw, ok := gzipWriterPool.Get().(*gzipWriter)
		if !ok {
			gw = newGzipWriter()
		}
		gw.reset(c.Writer)
		defer func() {
			_ = gw.Close()
			gzipWriterPool.Put(gw)
		}()

		c.Writer = gw
		c.Next()
	}
}
