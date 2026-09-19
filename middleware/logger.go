package middleware

import (
	"strconv"
	"strings"
	"sync"

	"github.com/domye/campus/pkg/constants"
	"github.com/gin-gonic/gin"
)

const RouteTagKey = "route_tag"

// loggerBuilder 复用 strings.Builder 避免每次请求分配
// ponytail: sync.Pool for strings.Builder avoids per-request alloc
type loggerBuilder struct {
	strings.Builder
}

var loggerBuilderPool = sync.Pool{
	New: func() any { return &loggerBuilder{} },
}

func SetUpLogger(server *gin.Engine) {
	server.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		var requestID string
		if param.Keys != nil {
			requestID, _ = param.Keys[constants.RequestIDKey].(string)
		}
		tag, _ := param.Keys[RouteTagKey].(string)
		if tag == "" {
			tag = "web"
		}

		b, _ := loggerBuilderPool.Get().(*loggerBuilder)
		b.Reset()
		// [GIN] 2006/01/02 - 15:04:05 | tag | requestID | 200 |        0s | 127.0.0.1 | GET /path
		b.WriteString("[GIN] ")
		b.WriteString(param.TimeStamp.Format("2006/01/02 - 15:04:05"))
		b.WriteString(" | ")
		b.WriteString(tag)
		b.WriteString(" | ")
		b.WriteString(requestID)
		b.WriteString(" | ")
		b.WriteString(strconv.Itoa(param.StatusCode))
		b.WriteString(" | ")
		b.WriteString(param.Latency.String())
		b.WriteString(" | ")
		b.WriteString(param.ClientIP)
		b.WriteString(" | ")
		b.WriteString(param.Method)
		b.WriteByte(' ')
		b.WriteString(param.Path)
		b.WriteByte('\n')

		result := b.String()
		loggerBuilderPool.Put(b)
		return result
	}))
}
