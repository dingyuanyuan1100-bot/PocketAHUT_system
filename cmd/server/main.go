package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/domye/campus/assets"
	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/composition"
	"github.com/domye/campus/internal/di"
	perfapp "github.com/domye/campus/internal/perf_metrics/application"
	userapp "github.com/domye/campus/internal/user/application"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/pkg/gopool"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/pkg/response"
	"github.com/domye/campus/router"
	"github.com/domye/campus/storage/database"
	perfdb "github.com/domye/campus/storage/database/perf_metrics"
	storageRedis "github.com/domye/campus/storage/redis"
	perfredis "github.com/domye/campus/storage/redis/perf_metrics"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

//nolint:funlen // 进程入口：资源初始化 → 中间件 → DI 装配 → 起服务 → 优雅关闭的顺序清单；
func main() {
	startTime := time.Now()

	db, redisClient, err := InitResources()
	if err != nil {
		logger.FatalLog("加载初始资源错误: " + err.Error())
		return
	}
	cfg := config.GetConfig()

	logger.SysLog(constants.SystemName + " " + constants.AppVersion + " started")
	applyGinMode(cfg)

	server := gin.New()
	registerMiddleware(server)

	// 存储仓库
	perfDBRepo := perfdb.NewRepo(db)
	perfRedisRepo := perfredis.NewRepo(redisClient)

	shutdown := make(chan struct{})

	// 创建 perf_metrics 服务，统一管理受控路径缓存和 flush loop
	perfSvc := perfapp.NewService(perfDBRepo, perfRedisRepo, cfg.PerfMetrics)
	perfSvc.StartFlushLoop(shutdown)

	// 全量请求性能监控中间件（共享 service 层的受控路径缓存）
	server.Use(middleware.PerfMetricsMiddleware(perfRedisRepo, perfSvc, shutdown))

	// 共享连接池
	sharedTransport := newSharedTransport()

	clientFactory, err := client.NewClientFactory(sharedTransport, cfg.Client.HTTPProxy, cfg.Dorm.BasicAuth)
	if err != nil {
		logger.FatalLog("初始化客户端工厂失败: " + err.Error())
		return
	}
	defer closeClientFactory(clientFactory)

	// ---------- DI 装配 ----------

	app := di.Init(&di.Input{
		ClientFactory: clientFactory,
		Config:        cfg,
		Shutdown:      shutdown,
		Templates: di.Templates{
			VerificationCode: assets.VerificationCodeTemplate,
			LowElectricity:   assets.LowElectricityTemplate,
			GradeUpdate:      assets.GradeUpdateTemplate,
		},
		DB:      db,
		Redis:   redisClient,
		PerfSvc: perfSvc,
	}, composition.Modules()...)
	if app == nil {
		return // Init 内部已打 FatalLog
	}

	// ---------- 路由注册 ----------

	if err := mountFrontends(server, app); err != nil {
		logger.FatalLog(err.Error())
		return
	}

	// HTTP Server
	port := strconv.Itoa(cfg.App.Port)
	logger.LogStartupSuccess(startTime, port)

	httpServer := &http.Server{
		Addr:         ":" + port,
		Handler:      server,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	gopool.Go(func() {
		logger.SysLog("HTTP 服务器已启动，监听端口 " + port)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.FatalLog("启动 HTTP 服务器失败: " + err.Error())
		}
	})

	<-quit
	logger.SysLog("正在关闭 HTTP 服务器...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		logger.FatalLog("HTTP 服务器关闭异常: " + err.Error())
	}

	// 通知所有后台 goroutine 退出（perf flush loop、scheduler 等）
	close(shutdown)
	// 确定性等待 perf flush loop 完成最终 flush（替代固定 sleep，避免数据丢失）
	waitPerfFlush(perfSvc)
	waitScheduler(app)

	// Logger flush 剩余日志后关闭（clientFactory 由 defer 兜底关闭，Close 幂等；
	// app.Logger 与全局 logger 是同一实例，只需一次 Stop）
	logger.Stop()
	storageRedis.CloseRedis(redisClient)

	logger.SysLog("HTTP 服务器已安全关闭")
}

// newSharedTransport 基于 net/http 默认 Transport 克隆后覆盖连接池参数。
func newSharedTransport() *http.Transport {
	base, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		// 默认 Transport 被替换过（非常规运行环境）：退回仅设置池参数的字面量，不 panic。
		return &http.Transport{MaxIdleConns: 100, MaxIdleConnsPerHost: 20, IdleConnTimeout: 90 * time.Second}
	}
	transport := base.Clone()
	transport.MaxIdleConns = 100
	transport.MaxIdleConnsPerHost = 20
	transport.IdleConnTimeout = 90 * time.Second
	transport.Proxy = nil
	return transport
}

// applyGinMode 按配置切换 Gin 运行模式并输出调试提示。
func applyGinMode(cfg *config.Config) {
	if cfg.App.GinMode != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}
	if cfg.App.Debug {
		logger.SysLog("以调试模式运行")
	}
}

// registerMiddleware 注册全局中间件：panic 恢复 + CORS/Gzip/RequestID/PoweredBy/日志。
func registerMiddleware(server *gin.Engine) {
	// 自定义 Panic 恢复中间件
	server.Use(gin.CustomRecovery(func(c *gin.Context, err any) {
		logger.SysLog(fmt.Sprintf("panic detected: method=%s path=%s error=%v", c.Request.Method, c.Request.URL.Path, err))
		// 走统一响应信封，否则客户端拿不到 code/errorCode，只能降级成通用「请求失败」。
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInternal, "服务内部错误"))
	}))

	server.Use(middleware.CORS())
	server.Use(middleware.Gzip())
	server.Use(middleware.RequestID())
	server.Use(middleware.PoweredBy())
	middleware.SetUpLogger(server)
}

// closeClientFactory 在进程退出前关闭所有上游连接。
func closeClientFactory(factory *client.ClientFactory) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = factory.Close(ctx)
}

// mountFrontends 挂载 admin/status 内嵌前端资源，并注册全部业务路由。
func mountFrontends(server *gin.Engine, app *di.Result) error {
	adminFS, err := httputil.NewCompressedEmbedFS(assets.AdminBuildFS, "web/admin/dist")
	if err != nil {
		return fmt.Errorf("初始化 admin 前端文件系统失败: %w", err)
	}
	statusFS, err := httputil.NewCompressedEmbedFS(assets.StatusBuildFS, "web/status/dist")
	if err != nil {
		return fmt.Errorf("初始化 status 前端文件系统失败: %w", err)
	}

	router.SetRouter(server, app.Registrants, adminFS, statusFS)
	return nil
}

// waitPerfFlush 等待 perf flush loop 完成最终 flush，超时则继续关闭。
func waitPerfFlush(perfSvc *perfapp.Service) {
	select {
	case <-perfSvc.Done():
		logger.SysLog("perf_metrics flush 已完成")
	case <-time.After(15 * time.Second):
		// 防御性兜底：DB/Redis 挂起时避免优雅关闭永久阻塞
		logger.SysError("等待 perf_metrics flush 超时(15s)，继续关闭")
	}
}

// waitScheduler 等待定时调度器完成在途任务，超时则继续关闭。
func waitScheduler(app *di.Result) {
	if app.SchedulerDone == nil {
		return
	}
	select {
	case <-app.SchedulerDone:
		logger.SysLog("定时调度器已完成关闭")
	case <-time.After(35 * time.Second):
		// Scheduler 内部最多等待在途任务 30 秒，额外留出 finalization 余量。
		logger.SysError("等待定时调度器关闭超时(35s)，继续关闭")
	}
}

func InitResources() (*gorm.DB, *redis.Client, error) {
	if err := config.Init(); err != nil {
		return nil, nil, err
	}

	cfg := config.GetConfig()

	loc, err := time.LoadLocation(cfg.App.Timezone)
	if err != nil {
		logger.FatalLog("加载时区配置失败: " + err.Error())
		return nil, nil, err
	}
	time.Local = loc

	if cfg.App.ConfigVersion != constants.ConfigVersion {
		logger.FatalLog("配置文件版本与程序要求的配置版本不匹配")
		return nil, nil, errors.New("配置文件版本与程序要求的配置版本不匹配，程序将退出。")
	}

	if cfg.App.Debug {
		generateSwaggerDocs()
	}

	logger.SetupLogger(cfg.App.LogDir, cfg.App.Debug)

	db, err := database.InitDB(cfg.Database.DSN, cfg.Database.MaxIdleConns, cfg.Database.MaxOpenConns, cfg.Database.MaxLifetime, cfg.App.Debug)
	if err != nil {
		logger.FatalLog("初始化数据库失败: " + err.Error())
		return nil, nil, err
	}

	redisClient, err := storageRedis.InitRedis(cfg.Redis.ConnString, cfg.Redis.PoolSize, cfg.App.Debug)
	if err != nil {
		return nil, nil, err
	}

	userapp.InitWeChatConfig()

	return db, redisClient, nil
}

func generateSwaggerDocs() {
	// swag 在模块根目录运行，-g 指向入口文件，-o 指向 docs 输出目录。
	// 注意：不能在 cmd/server 下运行（swag 搜索路径 ./ 会看不到 internal/ 的 handler）。
	// --parseDependencyLevel 1: 解析依赖包中的模型，否则别名 import（如 dormApp.X）无法解析类型。
	cmd := exec.Command("swag", "init", "-g", "cmd/server/main.go", "-o", "docs", "--parseDependencyLevel", "1")
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.SysLog("生成 Swagger 文档失败: " + err.Error())
		return
	}
	logger.SysLog("Swagger 文档已自动生成\n" + string(output))
}
