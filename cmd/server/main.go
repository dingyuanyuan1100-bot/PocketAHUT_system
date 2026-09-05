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
	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/pkg/gopool"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/router"
	"github.com/domye/campus/storage/database"
	perfdb "github.com/domye/campus/storage/database/perf_metrics"
	storageRedis "github.com/domye/campus/storage/redis"
	perfredis "github.com/domye/campus/storage/redis/perf_metrics"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

func main() {
	startTime := time.Now()

	db, redisClient, err := InitResources()
	if err != nil {
		logger.FatalLog("加载初始资源错误: " + err.Error())
		return
	}
	cfg := config.GetConfig()

	logger.SysLog(constants.SYSTEM_NAME + " " + constants.APP_VERSION + " started")

	if cfg.App.GinMode != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}
	if cfg.App.Debug {
		logger.SysLog("以调试模式运行")
	}

	server := gin.New()

	// 自定义 Panic 恢复中间件
	server.Use(gin.CustomRecovery(func(c *gin.Context, err any) {
		logger.SysLog(fmt.Sprintf("panic detected: method=%s path=%s error=%v", c.Request.Method, c.Request.URL.Path, err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": gin.H{
				"message": "服务内部错误",
				"type":    "campus_panic",
			},
		})
	}))

	// 注册中间件
	server.Use(middleware.CORS())
	server.Use(middleware.Gzip())
	server.Use(middleware.RequestId())
	server.Use(middleware.PoweredBy())
	middleware.SetUpLogger(server)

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
	sharedTransport := &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
		IdleConnTimeout:     90 * time.Second,
	}

	clientFactory, err := client.NewClientFactory(sharedTransport, cfg.Client.HTTPProxy, cfg.Dorm.BasicAuth)
	if err != nil {
		logger.FatalLog("初始化客户端工厂失败: " + err.Error())
		return
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = clientFactory.Close(ctx)
	}()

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
		DB:            db,
		Redis:         redisClient,
		PerfDBRepo:    perfDBRepo,
		PerfRedisRepo: perfRedisRepo,
		PerfSvc:       perfSvc,
	}, composition.Modules()...)
	if app == nil {
		return // Init 内部已打 FatalLog
	}

	// ---------- 路由注册 ----------

	adminFS, err := httputil.NewCompressedEmbedFS(assets.AdminBuildFS, "web/admin/dist")
	if err != nil {
		logger.FatalLog("初始化 admin 前端文件系统失败: " + err.Error())
		return
	}
	statusFS, err := httputil.NewCompressedEmbedFS(assets.StatusBuildFS, "web/status/dist")
	if err != nil {
		logger.FatalLog("初始化 status 前端文件系统失败: " + err.Error())
		return
	}

	router.SetRouter(server, app.Registrants, adminFS, statusFS)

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
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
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
	select {
	case <-perfSvc.Done():
		logger.SysLog("perf_metrics flush 已完成")
	case <-time.After(15 * time.Second):
		// 防御性兜底：DB/Redis 挂起时避免优雅关闭永久阻塞
		logger.SysError("等待 perf_metrics flush 超时(15s)，继续关闭")
	}
	if app.SchedulerDone != nil {
		select {
		case <-app.SchedulerDone:
			logger.SysLog("定时调度器已完成关闭")
		case <-time.After(35 * time.Second):
			// Scheduler 内部最多等待在途任务 30 秒，额外留出 finalization 余量。
			logger.SysError("等待定时调度器关闭超时(35s)，继续关闭")
		}
	}

	// Logger flush 剩余日志后关闭（clientFactory 由 defer 兜底关闭，Close 幂等）
	logger.Stop()
	if app.Logger != nil {
		app.Logger.Stop()
	}
	storageRedis.CloseRedis(redisClient)

	logger.SysLog("HTTP 服务器已安全关闭")
}

func InitResources() (*gorm.DB, *redis.Client, error) {
	if err := config.Init(); err != nil {
		return nil, nil, err
	}

	cfg := config.GetConfig()

	if loc, err := time.LoadLocation(cfg.App.Timezone); err == nil {
		time.Local = loc
	} else {
		logger.FatalLog("加载时区配置失败: " + err.Error())
		return nil, nil, err
	}

	if cfg.App.ConfigVersion != constants.CONFIG_VERSION {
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
