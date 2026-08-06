package middleware

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func performGzipRequest(t *testing.T, path string, acceptEncoding string, body []byte, contentType string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(Gzip())
	r.GET(path, func(c *gin.Context) {
		if contentType != "" {
			c.Header("Content-Type", contentType)
		}
		_, err := c.Writer.Write(body)
		require.NoError(t, err)
	})

	req := httptest.NewRequest(http.MethodGet, path, nil)
	if acceptEncoding != "" {
		req.Header.Set("Accept-Encoding", acceptEncoding)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestGzipCompressesLargeResponseWhenClientAcceptsGzip(t *testing.T) {
	payload := []byte(strings.Repeat("compressed payload ", 100)) // > gzipMinSize
	w := performGzipRequest(t, "/gzip", "br, gzip", payload, "")
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "gzip", w.Header().Get("Content-Encoding"))
	require.Equal(t, "Accept-Encoding", w.Header().Get("Vary"))

	reader, err := gzip.NewReader(w.Body)
	require.NoError(t, err)
	defer reader.Close()

	body, err := io.ReadAll(reader)
	require.NoError(t, err)
	require.Equal(t, string(payload), string(body))
}

func TestGzipLeavesSmallResponsePlain(t *testing.T) {
	// 小于 gzipMinSize 的响应应透传，不设置 Content-Encoding。
	payload := []byte("compressed payload")
	w := performGzipRequest(t, "/gzip", "gzip", payload, "")
	require.Equal(t, http.StatusOK, w.Code)
	require.Empty(t, w.Header().Get("Content-Encoding"))
	require.Equal(t, string(payload), w.Body.String())
}

func TestGzipLeavesResponsePlainWhenClientDoesNotAcceptGzip(t *testing.T) {
	w := performGzipRequest(t, "/gzip", "br", []byte(strings.Repeat("x", gzipMinSize+100)), "")
	require.Equal(t, http.StatusOK, w.Code)
	require.Empty(t, w.Header().Get("Content-Encoding"))
	require.Equal(t, strings.Repeat("x", gzipMinSize+100), w.Body.String())
}

func TestGzipSkipsBinaryContentType(t *testing.T) {
	payload := []byte(strings.Repeat("y", gzipMinSize+100))
	w := performGzipRequest(t, "/img", "gzip", payload, "image/png")
	require.Equal(t, http.StatusOK, w.Code)
	require.Empty(t, w.Header().Get("Content-Encoding"))
	require.Equal(t, string(payload), w.Body.String())
}

func TestGzipSkipsStaticAssetPaths(t *testing.T) {
	payload := []byte(strings.Repeat("z", gzipMinSize+100))
	for _, path := range []string{"/assets/app.js", "/status/assets/index.css"} {
		w := performGzipRequest(t, path, "gzip", payload, "")
		require.Equal(t, http.StatusOK, w.Code)
		require.Empty(t, w.Header().Get("Content-Encoding"), "path %s should skip gzip", path)
		require.Equal(t, string(payload), w.Body.String(), "path %s should pass through", path)
	}
}

func TestGzipCompressesWriteStringContent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Gzip())
	r.GET("/str", func(c *gin.Context) {
		_, _ = c.Writer.WriteString(strings.Repeat("str content ", 100))
	})

	req := httptest.NewRequest(http.MethodGet, "/str", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, "gzip", w.Header().Get("Content-Encoding"))
	reader, err := gzip.NewReader(w.Body)
	require.NoError(t, err)
	defer reader.Close()
	body, err := io.ReadAll(reader)
	require.NoError(t, err)
	require.Equal(t, strings.Repeat("str content ", 100), string(body))
}

func TestGzipRemovesContentLengthOnCompression(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Gzip())
	payload := strings.Repeat("len content ", 100)
	r.GET("/len", func(c *gin.Context) {
		c.Header("Content-Type", "application/json")
		c.Header("Content-Length", "99999")
		_, _ = c.Writer.Write([]byte(payload))
	})

	req := httptest.NewRequest(http.MethodGet, "/len", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, "gzip", w.Header().Get("Content-Encoding"))
	require.Empty(t, w.Header().Get("Content-Length"), "Content-Length must be removed when compressing")

	reader, err := gzip.NewReader(w.Body)
	require.NoError(t, err)
	defer reader.Close()
	body, err := io.ReadAll(reader)
	require.NoError(t, err)
	require.Equal(t, payload, string(body))
}
