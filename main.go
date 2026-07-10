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
	"syscall"
	"time"

	"github.com/domye/campus/client"
	"github.com/domye/campus/common"
	"github.com/domye/campus/config"
	"github.com/domye/campus/controller"
	"github.com/domye/campus/logger"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
	"github.com/domye/campus/service"
	canteenDB "github.com/domye/campus/storage/database/canteen"
	commentDB "github.com/domye/campus/storage/database/comment"
	"github.com/domye/campus/storage/database"
	notificationDB "github.com/domye/campus/storage/database/notification"
	"github.com/gin-gonic/gin"
)

//go:embed web/admin/dist
var adminBuildFS embed.FS

//go:embed web/admin/dist/index.html
var adminIndexPage []byte

//go:embed templates/mail/verification_code.html
var verificationCodeTemplate []byte

//go:embed templates/mail/low_electricity.html
var lowElectricityTemplate []byte

//go:embed templates/mail/grade_update.html
var gradeUpdateTemplate []byte

func main() {
	// 记录启动时间，用于计算启动耗时
	startTime := time.Now()

	// 初始化所有基础资源（.env、数据库、Redis、日志等）
	err := InitResources()
	if err != nil {
		common.FatalLog("加载初始资源错误: " + err.Error())
		return
	}
	common.SysLog(common.SYSTEM_NAME + " " + common.APP_VERSION + " started")

	// 非 debug 模式下切换到 Release 模式以提升性能
	if config.GinMode() != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}
	if config.DebugEnabled() {
		common.SysLog("以调试模式运行")
	}

	// 创建 Gin 引擎实例（不含默认中间件）
	server := gin.New()

	// 启动数据清理协程（后台运行）
	shutdown := make(chan struct{})
	statsService := service.NewStatsService()
	common.Go(func() { statsService.StartCleanup(shutdown) })
	common.Go(func() { service.StartAuthTokenCleanup(shutdown) })

	// 优雅关闭时通知清理协程退出
	defer close(shutdown)

	// 自定义 Panic 恢复中间件，捕获异常并返回友好的错误信息
	server.Use(gin.CustomRecovery(func(c *gin.Context, err any) {
		common.SysLog(fmt.Sprintf("panic detected: method=%s path=%s error=%v", c.Request.Method, c.Request.URL.Path, err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": gin.H{
				"message": fmt.Sprintf("服务内部错误: %v", err),
				"type":    "campus_panic",
			},
		})
	}))

	// 注册中间件（按执行顺序）
	server.Use(middleware.CORS())            // CORS 跨域中间件
	server.Use(middleware.Gzip())            // Gzip 响应压缩
	server.Use(middleware.RequestId())       // 为每个请求生成唯一ID
	server.Use(middleware.PoweredBy())       // 添加响应头 X-Powered-By
	middleware.SetUpLogger(server)           // 访问日志中间件
	server.Use(middleware.StatsMiddleware()) // 全量请求采集中间件

	// 共享的连接池，在各个需要http的客户端中复用
	sharedTransport := &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
		IdleConnTimeout:     90 * time.Second,
	}

	clientFactory, err := client.NewClientFactory(sharedTransport)
	if err != nil {
		common.FatalLog("初始化客户端工厂失败: " + err.Error())
		return
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = clientFactory.Close(ctx)
	}()

	dormClient := clientFactory.NewDormClient()
	dormService := service.NewDormService(dormClient)
	dormHandler := controller.NewDormHandler(&dormService)

	laundryClient := clientFactory.NewLaundryClient()
	laundryService := service.NewLaundryService(laundryClient)
	laundryHandler := controller.NewLaundryHandler(&laundryService)

	electricityClient := clientFactory.NewElectricityClient()
	electricityService := service.NewElectricityService(electricityClient)
	electricityHandler := controller.NewElectricityHandler(&electricityService)

	classroomClient := clientFactory.NewClassroomClient()
	classroomService := service.NewClassroomService(classroomClient)
	classroomHandler := controller.NewClassroomHandler(&classroomService)

	vpnCasClient := clientFactory.NewVpnCasClient()
	vpnCasService := service.NewVpnCasService(vpnCasClient)

	jwxtClient := clientFactory.NewJwxtClient()
	var jwxtVpn *service.VpnCasService
	if config.JwxtVpnEnabled() {
		jwxtVpn = vpnCasService
	}
	jwxtService := service.NewJwxtService(jwxtClient, jwxtVpn)
	jwxtHandler := controller.NewJwxtHandler(&jwxtService)

	newsService := service.NewNewsService()
	newsHandler := controller.NewNewsHandler(newsService)

	service.VerificationCodeTemplate = verificationCodeTemplate
	mailVerificationService, err := service.NewVerificationMailService(clientFactory.MailClient())
	if err != nil {
		common.FatalLog("初始化邮箱验证码服务失败: " + err.Error())
		return
	}
	emailVerifyHandler := controller.NewEmailVerifyHandler(mailVerificationService)
	authHandler := controller.NewAuthHandler(mailVerificationService)

	// statsService 已在上方初始化并用于启动后台清理协程，这里复用同一个实例，避免重复声明/重复创建。
	statsHandler := controller.NewStatsHandler(statsService)

	db := database.GetDB()
	canteenService := service.NewCanteenService(canteenDB.NewRepo(db))
	canteenHandler := controller.NewCanteenHandler(canteenService)

	libraryService := service.NewLibraryService()
	libraryHandler := controller.NewLibraryHandler(libraryService)

	// 为新闻服务注入 VPN 服务（jwc 文章访问：有 VPN 绑定用户走代理，无绑定走直连）
	newsService.SetVpnClient(vpnCasService)

	userHandler := controller.NewUserHandler(&dormService, &jwxtService, vpnCasService)

	commentService := service.NewCommentService(commentDB.NewRepo(db))
	commentHandler := controller.NewCommentHandler(commentService)

	notificationService := service.NewNotificationService(notificationDB.NewRepo(db))
	notificationHandler := controller.NewNotificationHandler(notificationService)

	taskHandler := controller.NewTaskHandler()

	// 定时任务调度器
	if config.SchedulerEnabled() {
		scheduler := service.NewScheduler(&electricityService, &jwxtService, clientFactory.MailClient())
		if err := scheduler.SetElectricityTemplate(lowElectricityTemplate); err != nil {
			common.SysError(err.Error())
		}
		if err := scheduler.SetGradeTemplate(gradeUpdateTemplate); err != nil {
			common.SysError(err.Error())
		}
		controller.SetGlobalScheduler(scheduler)
		common.Go(func() { scheduler.Start(context.Background()) })
	}

	// 设置所有路由
	router.SetRouter(server, router.Dependencies{
		DormHandler:         dormHandler,
		LaundryHandler:      laundryHandler,
		ElectricityHandler:  electricityHandler,
		ClassroomHandler:    classroomHandler,
		JwxtHandler:         jwxtHandler,
		NewsHandler:         newsHandler,
		StatsHandler:        statsHandler,
		CanteenHandler:      canteenHandler,
		LibraryHandler:      libraryHandler,
		UserHandler:         userHandler,
		EmailVerifyHandler:  emailVerifyHandler,
		AuthHandler:         authHandler,
		NotificationHandler: notificationHandler,
		CommentHandler:      commentHandler,
		TaskHandler:         taskHandler,
		AdminFS:             adminBuildFS,
		AdminIndexPage:      adminIndexPage,
	})
	// 获取监听端口：使用环境变量 PORT，未设置时使用默认值
	port := config.ServerPort()

	// 输出启动成功信息（包含耗时和端口号）
	common.LogStartupSuccess(startTime, port)

	// 配置 http.Server 超时，防止慢客户端导致 goroutine 泄漏
	httpServer := &http.Server{
		Addr:         ":" + port,
		Handler:      server,
		ReadTimeout:  30 * time.Second,  // 读取请求体的超时
		WriteTimeout: 30 * time.Second,  // 写出响应的超时
		IdleTimeout:  120 * time.Second, // 闲置连接的超时
	}

	// 优雅关闭：监听 SIGINT/SIGTERM 信号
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

	// 优雅关闭日志缓冲协程（刷完未写入的日志）
	logger.Stop()

	// 释放 Redis 连接
	common.CloseRedis()

	common.SysLog("HTTP 服务器已安全关闭")
}

func InitResources() error {
	if err := config.Init(); err != nil {
		return err
	}

	// 设置默认时区
	if loc, err := time.LoadLocation(config.Timezone()); err == nil {
		time.Local = loc
	} else {
		common.FatalLog("加载时区配置失败: " + err.Error())
		return err
	}

	if config.ConfigVersion() != common.CONFIG_VERSION {
		common.FatalLog("配置文件版本与程序要求的配置版本不匹配")
		return errors.New("配置文件版本与程序要求的配置版本不匹配，程序将退出。")
	}

	// Debug 模式下自动生成 Swagger 文档
	if config.DebugEnabled() {
		generateSwaggerDocs()
	}

	// 初始化日志系统（文件路径、级别、格式等）
	logger.SetupLogger()

	// 初始化主数据库（GORM 自动迁移表结构）
	if err := database.InitDB(); err != nil {
		common.FatalLog("初始化数据库失败: " + err.Error())
		return err
	}

	// 初始化 Redis 客户端（如果配置了 Redis 地址）
	if err := common.InitRedisClient(); err != nil {
		return err
	}

	// 初始化微信配置
	common.InitWeChatConfig()

	return nil
}

// generateSwaggerDocs 自动生成 Swagger 文档
func generateSwaggerDocs() {
	cmd := exec.Command("swag", "init", "-g", "main.go", "-o", "./docs")
	output, err := cmd.CombinedOutput()
	if err != nil {
		common.SysLog("生成 Swagger 文档失败: " + err.Error())
		return
	}
	common.SysLog("Swagger 文档已自动生成\n" + string(output))
}
