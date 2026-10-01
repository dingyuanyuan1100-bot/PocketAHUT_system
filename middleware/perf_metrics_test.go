package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/alicebob/miniredis/v2"
	"github.com/domye/campus/config"
	perfapp "github.com/domye/campus/internal/perf_metrics/application"
	perfdb "github.com/domye/campus/storage/database/perf_metrics"
	perfredis "github.com/domye/campus/storage/redis/perf_metrics"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/require"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// newPerfMetricsDeps 构造 middleware 测试所需的 perf 依赖：
// DB 走 sqlmock（未声明 SQL 即确定性报错，受控路径缓存保持为空），Redis 走 miniredis。
func newPerfMetricsDeps(t *testing.T) (*perfredis.Repo, *perfapp.Service) {
	t.Helper()
	sqlDB, _, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })
	db, err := gorm.Open(gormpostgres.New(gormpostgres.Config{Conn: sqlDB}), &gorm.Config{
		DisableAutomaticPing: true,
	})
	require.NoError(t, err)

	rdb := redis.NewClient(&redis.Options{Addr: miniredis.RunT(t).Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	return perfredis.NewRepo(rdb), perfapp.NewService(perfdb.NewRepo(db), nil, config.PerfMetricsConfig{BucketMinutes: 5})
}

// TestPerfMetricsMiddlewareRestoresWriter 中间件返回后必须把 c.Writer 还原成原始 writer。
// 回归：bodyCaptureWriter 归还进 sync.Pool 后 c.Writer 仍指向它，而位于外层的
// gin.Logger 在 c.Next() 之后才读 c.Writer.Status()/Size() —— 读到的是已被其他请求
// 复用的池对象（访问日志串号 + 数据竞争）。
func TestPerfMetricsMiddlewareRestoresWriter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	redisRepo, svc := newPerfMetricsDeps(t)
	shutdown := make(chan struct{})
	t.Cleanup(func() { close(shutdown) })

	var writerInHandler gin.ResponseWriter
	var writerAfterChain gin.ResponseWriter
	r := gin.New()
	// 外层中间件模拟 gin.Logger 的读取时机。
	r.Use(func(c *gin.Context) {
		c.Next()
		writerAfterChain = c.Writer
	})
	r.Use(PerfMetricsMiddleware(redisRepo, svc, shutdown))
	r.GET("/api/probe", func(c *gin.Context) {
		writerInHandler = c.Writer
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/probe", nil))

	require.IsType(t, &bodyCaptureWriter{}, writerInHandler, "处理器内应看到捕获 writer")
	_, stillCapture := writerAfterChain.(*bodyCaptureWriter)
	require.False(t, stillCapture,
		"中间件返回后 c.Writer 不得仍指向已归还协程池的 bodyCaptureWriter")
}
