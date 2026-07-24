package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/domye/campus/client"
	"github.com/domye/campus/common"
	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/di"
	"github.com/domye/campus/internal/shared"
	"github.com/domye/campus/logger"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/router"
	"github.com/domye/campus/storage/database"
	perfdb "github.com/domye/campus/storage/database/perf_metrics"
	storageRedis "github.com/domye/campus/storage/redis"
	perfredis "github.com/domye/campus/storage/redis/perf_metrics"
	statsCache "github.com/domye/campus/storage/redis/stats"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

//go:embed web/admin/dist
var adminBuildFS embed.FS

//go:embed web/admin/dist/index.html
var adminIndexPage []byte

//go:embed web/status/dist
var statusBuildFS embed.FS

//go:embed web/status/dist/index.html
var statusIndexPage []byte

//go:embed templates/mail/verification_code.html
var verificationCodeTemplate []byte

//go:embed templates/mail/low_electricity.html
var lowElectricityTemplate []byte

//go:embed templates/mail/grade_update.html
var gradeUpdateTemplate []byte

func main() {
	startTime := time.Now()

	db, redisClient, err := InitResources()
	if err != nil {
		common.FatalLog("加载初始资源错误: " + err.Error())
		return
	}
	cfg := config.GetConfig()

	common.SysLog(constants.SYSTEM_NAME + " " + constants.APP_VERSION + " started")

	if cfg.App.GinMode != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}
	if cfg.App.Debug {
		common.SysLog("以调试模式运行")
	}

	server := gin.New()

	// 自定义 Panic 恢复中间件
	server.Use(gin.CustomRecovery(func(c *gin.Context, err any) {
		common.SysLog(fmt.Sprintf("panic detected: method=%s path=%s error=%v", c.Request.Method, c.Request.URL.Path, err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": gin.H{
				"message": fmt.Sprintf("服务内部错误: %v", err),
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
	statsRepo := statsCache.NewStatsRepo(redisClient)

	shutdown := make(chan struct{})
	defer close(shutdown)

	// 中间件：优先使用性能监控，fallback 到原有 stats
	if cfg.PerfMetrics.Enabled != nil && *cfg.PerfMetrics.Enabled {
		server.Use(middleware.PerfMetricsMiddleware(perfRedisRepo, perfDBRepo, shutdown))
	} else {
		server.Use(middleware.StatsMiddleware(statsRepo))
	}

	// 共享连接池
	sharedTransport := &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
		IdleConnTimeout:     90 * time.Second,
	}

	clientFactory, err := client.NewClientFactory(sharedTransport, cfg.Client.HTTPProxy)
	if err != nil {
		common.FatalLog("初始化客户端工厂失败: " + err.Error())
		return
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = clientFactory.Close(ctx)
	}()

	recorder := shared.NewRecorder()

	// ---------- DI 装配 ----------

	app := di.Init(&di.Input{
		ClientFactory: clientFactory,
		Config:        cfg,
		Recorder:      recorder,
		Shutdown:      shutdown,
		Templates: di.Templates{
			VerificationCode: verificationCodeTemplate,
			LowElectricity:   lowElectricityTemplate,
			GradeUpdate:      gradeUpdateTemplate,
		},
		DB:            db,
		Redis:         redisClient,
		StatsRepo:     statsRepo,
		PerfDBRepo:    perfDBRepo,
		PerfRedisRepo: perfRedisRepo,
	})
	if app == nil {
		return // Init 内部已打 FatalLog
	}

	// ---------- 路由注册 ----------

	router.SetRouter(server, app.Registrants, adminBuildFS, adminIndexPage, statusBuildFS, statusIndexPage)

	// HTTP Server
	port := strconv.Itoa(cfg.App.Port)
	common.LogStartupSuccess(startTime, port)

	httpServer := &http.Server{
		Addr:         ":" + port,
		Handler:      server,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	common.Go(func() {
		common.SysLog("HTTP 服务器已启动，监听端口 " + port)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			common.FatalLog("启动 HTTP 服务器失败: " + err.Error())
		}
	})

	<-quit
	common.SysLog("正在关闭 HTTP 服务器...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		common.FatalLog("HTTP 服务器关闭异常: " + err.Error())
	}

	if err := clientFactory.Close(ctx); err != nil {
		common.SysError("邮件客户端关闭异常: " + err.Error())
	}

	logger.Stop()
	storageRedis.CloseRedis(redisClient)

	common.SysLog("HTTP 服务器已安全关闭")
}

func InitResources() (*gorm.DB, *redis.Client, error) {
	if err := config.Init(); err != nil {
		return nil, nil, err
	}

	cfg := config.GetConfig()

	if loc, err := time.LoadLocation(cfg.App.Timezone); err == nil {
		time.Local = loc
	} else {
		common.FatalLog("加载时区配置失败: " + err.Error())
		return nil, nil, err
	}

	if cfg.App.ConfigVersion != constants.CONFIG_VERSION {
		common.FatalLog("配置文件版本与程序要求的配置版本不匹配")
		return nil, nil, errors.New("配置文件版本与程序要求的配置版本不匹配，程序将退出。")
	}

	if cfg.App.Debug {
		generateSwaggerDocs()
	}

	logger.SetupLogger(cfg.App.LogDir, cfg.App.Debug)

	db, err := database.InitDB(cfg.Database.DSN, cfg.Database.MaxIdleConns, cfg.Database.MaxOpenConns, cfg.Database.MaxLifetime, cfg.App.Debug)
	if err != nil {
		common.FatalLog("初始化数据库失败: " + err.Error())
		return nil, nil, err
	}

	redisClient, err := storageRedis.InitRedis(cfg.Redis.ConnString, cfg.Redis.PoolSize, cfg.App.Debug)
	if err != nil {
		return nil, nil, err
	}

	common.InitWeChatConfig()

	return db, redisClient, nil
}

func generateSwaggerDocs() {
	cmd := exec.Command("swag", "init", "-g", "main.go", "-o", "./docs")
	output, err := cmd.CombinedOutput()
	if err != nil {
		common.SysLog("生成 Swagger 文档失败: " + err.Error())
		return
	}
	common.SysLog("Swagger 文档已自动生成\n" + string(output))
}
