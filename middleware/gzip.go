package middleware

import (
	"compress/gzip"
	"io"
	"strings"

	"github.com/gin-gonic/gin"
)

type gzipWriter struct {
	gin.ResponseWriter
	writer io.Writer
}

func (g *gzipWriter) Write(data []byte) (int, error) {
	return g.writer.Write(data)
}

// Gzip 响应压缩中间件
// 对客户端 Accept-Encoding 包含 gzip 的请求进行响应压缩
func Gzip() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 仅对 API 响应进行压缩
		if !strings.HasPrefix(c.Request.URL.Path, "/") {
			c.Next()
			return
		}

		// 检查客户端是否支持 gzip
		acceptEncoding := c.GetHeader("Accept-Encoding")
		if !strings.Contains(acceptEncoding, "gzip") {
			c.Next()
			return
		}

		// 设置 Content-Encoding 头
		c.Header("Content-Encoding", "gzip")
		c.Header("Vary", "Accept-Encoding")

		// 创建 gzip writer 替换 ResponseWriter
		gz := gzip.NewWriter(c.Writer)
		defer gz.Close()

		c.Writer = &gzipWriter{
			ResponseWriter: c.Writer,
			writer:         gz,
		}

		c.Next()
	}
}
