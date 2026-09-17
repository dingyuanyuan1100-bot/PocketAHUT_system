package middleware

import (
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// TestGzipDoesNotBufferEventStream 流式响应（SSE）必须在 Flush 后立即可读。
// 回归：压缩路径会把小于 1KB 的块扣在缓冲里等阈值，Flush 又不冲刷缓冲，
// 导致小程序/浏览器长时间收不到任何分块（表现为「返回为空」）。
func TestGzipDoesNotBufferEventStream(t *testing.T) {
	gin.SetMode(gin.TestMode)

	release := make(chan struct{})
	// 用 defer 而非 t.Cleanup：必须在 srv.Close()（Cleanup 阶段）之前放行 handler，
	// 否则 Close 会等待仍在执行的 SSE handler 而阻塞。
	defer close(release)

	r := gin.New()
	r.Use(Gzip())
	r.GET("/sse", func(c *gin.Context) {
		c.Header("Content-Type", "text/event-stream; charset=utf-8")
		c.Status(http.StatusOK)
		c.Writer.Flush()
		_, _ = c.Writer.WriteString("data: {\"content\":\"第一块\"}\n\n")
		c.Writer.Flush()
		// 保持连接不结束：模拟上游仍在生成后续分块。
		<-release
	})

	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/sse", nil)
	require.NoError(t, err)
	// 使用默认 client：Go 会自动带 Accept-Encoding: gzip 并透明解压，
	// 因此这里读到的是最终用户视角的内容。
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	t.Cleanup(func() { _ = resp.Body.Close() })

	require.Empty(t, resp.Header.Get("Content-Encoding"), "SSE 不应被压缩")

	buf := make([]byte, 128)
	n, err := resp.Body.Read(buf)

	require.NoError(t, err, "首块应在 Flush 后立即可读，而不是等到响应结束")
	require.Contains(t, string(buf[:n]), "data: ")
}

// TestGzipFlushReleasesBufferedChunk 小响应在 Flush 时同样必须立刻送达。
func TestGzipFlushReleasesBufferedChunk(t *testing.T) {
	gin.SetMode(gin.TestMode)

	release := make(chan struct{})
	// 用 defer 而非 t.Cleanup：必须在 srv.Close()（Cleanup 阶段）之前放行 handler，
	// 否则 Close 会等待仍在执行的 SSE handler 而阻塞。
	defer close(release)

	r := gin.New()
	r.Use(Gzip())
	r.GET("/stream", func(c *gin.Context) {
		c.Header("Content-Type", "application/json")
		c.Status(http.StatusOK)
		_, _ = c.Writer.WriteString(`{"partial":true}`)
		c.Writer.Flush()
		<-release
	})

	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/stream", nil)
	require.NoError(t, err)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	t.Cleanup(func() { _ = resp.Body.Close() })

	buf := make([]byte, 128)
	n, err := resp.Body.Read(buf)

	require.NoError(t, err, "Flush 后的缓冲内容应立即送达")
	require.Contains(t, string(buf[:n]), "partial")
}

// TestWrappedResponseWriterExposesUnwrap 两层包装器必须把 Unwrap 接到下一层，
// 否则 http.ResponseController 穿不到真实 writer，无法按请求清除 WriteTimeout。
func TestWrappedResponseWriterExposesUnwrap(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())

	capture := &bodyCaptureWriter{ResponseWriter: c.Writer, maxBytes: maxBodyCaptureBytes}
	gw := &gzipWriter{ResponseWriter: capture}
	gw.gz = gzip.NewWriter(nil)

	require.Equal(t, http.ResponseWriter(capture), gw.Unwrap())
	require.Equal(t, http.ResponseWriter(c.Writer), capture.Unwrap())
}

// TestResponseControllerClearsServerWriteTimeoutForStream 长流必须能活过 http.Server.WriteTimeout。
// 回归：WriteTimeout 是整条响应的一次性截止，Flush 不重置它，SSE 会在预算耗尽时被硬切断。
func TestResponseControllerClearsServerWriteTimeoutForStream(t *testing.T) {
	gin.SetMode(gin.TestMode)

	const chunks = 6
	const chunkInterval = 300 * time.Millisecond

	r := gin.New()
	r.Use(Gzip())
	r.GET("/sse", func(c *gin.Context) {
		c.Header("Content-Type", "text/event-stream")
		if err := http.NewResponseController(c.Writer).SetWriteDeadline(time.Time{}); err != nil {
			// 在主 goroutine 断言，这里只把失败写进响应体。
			_, _ = c.Writer.WriteString("DEADLINE-ERR:" + err.Error())
			return
		}
		c.Status(http.StatusOK)
		c.Writer.Flush()
		for i := 0; i < chunks; i++ {
			_, _ = fmt.Fprintf(c.Writer, "data: %d\n\n", i)
			c.Writer.Flush()
			time.Sleep(chunkInterval)
		}
	})

	srv := httptest.NewUnstartedServer(r)
	// 写预算远短于整条流的时长。
	srv.Config.WriteTimeout = 2 * chunkInterval
	srv.Start()
	t.Cleanup(srv.Close)

	resp, err := http.Get(srv.URL + "/sse")
	require.NoError(t, err)
	t.Cleanup(func() { _ = resp.Body.Close() })

	body, err := io.ReadAll(resp.Body)

	require.NoError(t, err, "长流不应被 WriteTimeout 切断")
	require.NotContains(t, string(body), "DEADLINE-ERR", "ResponseController 应能穿透包装器")
	require.Equal(t, chunks, strings.Count(string(body), "data: "))
}
