package middleware

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func performGzipRequest(t *testing.T, acceptEncoding string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(Gzip())
	r.GET("/gzip", func(c *gin.Context) {
		_, err := c.Writer.Write([]byte("compressed payload"))
		require.NoError(t, err)
	})

	req := httptest.NewRequest(http.MethodGet, "/gzip", nil)
	if acceptEncoding != "" {
		req.Header.Set("Accept-Encoding", acceptEncoding)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestGzipCompressesResponseWhenClientAcceptsGzip(t *testing.T) {
	w := performGzipRequest(t, "br, gzip")
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "gzip", w.Header().Get("Content-Encoding"))
	require.Equal(t, "Accept-Encoding", w.Header().Get("Vary"))

	reader, err := gzip.NewReader(w.Body)
	require.NoError(t, err)
	defer reader.Close()

	body, err := io.ReadAll(reader)
	require.NoError(t, err)
	require.Equal(t, "compressed payload", string(body))
}

func TestGzipLeavesResponsePlainWhenClientDoesNotAcceptGzip(t *testing.T) {
	w := performGzipRequest(t, "br")
	require.Equal(t, http.StatusOK, w.Code)
	require.Empty(t, w.Header().Get("Content-Encoding"))
	require.Equal(t, "compressed payload", w.Body.String())
}
