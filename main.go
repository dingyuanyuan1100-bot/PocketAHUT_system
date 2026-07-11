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
	canteenApp "github.com/domye/campus/internal/canteen/application"
	canteenInterfaces "github.com/domye/campus/internal/canteen/interfaces"
	classroomApp "github.com/domye/campus/internal/classroom/application"
	classroomInterfaces "github.com/domye/campus/internal/classroom/interfaces"
	commentApp "github.com/domye/campus/internal/comment/application"
	commentInterfaces "github.com/domye/campus/internal/comment/interfaces"
	dormApp "github.com/domye/campus/internal/dorm/application"
	dormInterfaces "github.com/domye/campus/internal/dorm/interfaces"
	electricityApp "github.com/domye/campus/internal/electricity/application"
	electricityInterfaces "github.com/domye/campus/internal/electricity/interfaces"
	jwxtApp "github.com/domye/campus/internal/jwxt/application"
	jwxtInterfaces "github.com/domye/campus/internal/jwxt/interfaces"
	laundryApp "github.com/domye/campus/internal/laundry/application"
	laundryInterfaces "github.com/domye/campus/internal/laundry/interfaces"
	libApp "github.com/domye/campus/internal/library/application"
	libInterfaces "github.com/domye/campus/internal/library/interfaces"
	"github.com/domye/campus/internal/mail"
	newsApp "github.com/domye/campus/internal/news/application"
	newsInterfaces "github.com/domye/campus/internal/news/interfaces"
	notificationApp "github.com/domye/campus/internal/notification/application"
	notificationInterfaces "github.com/domye/campus/internal/notification/interfaces"
	schedulerApp "github.com/domye/campus/internal/scheduler/application"
	schedulerInterfaces "github.com/domye/campus/internal/scheduler/interfaces"
	"github.com/domye/campus/internal/shared"
	statsApp "github.com/domye/campus/internal/stats/application"
	statsInterfaces "github.com/domye/campus/internal/stats/interfaces"
	userApp "github.com/domye/campus/internal/user/application"
	userInterfaces "github.com/domye/campus/internal/user/interfaces"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/logger"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
	"github.com/domye/campus/storage/database"
	storageRedis "github.com/domye/campus/storage/redis"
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
	startTime := time.Now()

	err := InitResources()
	if err != nil {
		common.FatalLog("加载初始资源错误: " + err.Error())
		return
	}
	common.SysLog(common.SYSTEM_NAME + " " + common.APP_VERSION + " started")

	if config.GinMode() != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}
	if config.DebugEnabled() {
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
	server.Use(middleware.StatsMiddleware())

	// 共享连接池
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

	recorder := shared.NewRecorder()

	// ---------- 领域层装配（按依赖顺序） ----------

	dormClient := clientFactory.NewDormClient()
	dormSvc := dormApp.NewService(dormClient, recorder)
	dormHandler := dormInterfaces.NewHandler(dormSvc)

	laundryClient := clientFactory.NewLaundryClient()
	laundrySvc := laundryApp.NewService(laundryClient)
	laundryHandler := laundryInterfaces.NewHandler(laundrySvc)

	electricityClient := clientFactory.NewElectricityClient()
	electricitySvc := electricityApp.NewService(electricityClient)
	electricityHandler := electricityInterfaces.NewHandler(electricitySvc)

	classroomClient := clientFactory.NewClassroomClient()
	classroomSvc := classroomApp.NewService(classroomClient)
	classroomHandler := classroomInterfaces.NewHandler(classroomSvc)

	vpnCasClient := clientFactory.NewVpnCasClient()
	vpnCasSvc := vpncasApp.NewService(vpnCasClient)

	jwxtClient := clientFactory.NewJwxtClient()
	var jwxtVpn *vpncasApp.Service
	if config.JwxtVpnEnabled() {
		jwxtVpn = vpnCasSvc
	}
	jwxtSvc := jwxtApp.NewService(jwxtClient, jwxtVpn)
	jwxtHandler := jwxtInterfaces.NewHandler(jwxtSvc)

	newsSvc := newsApp.NewService()
	newsHandler := newsInterfaces.NewHandler(newsSvc)
	newsSvc.SetVpnClient(vpnCasSvc)

	// 邮箱验证码服务（需要嵌入模板，在 NewService 前赋值）
	mail.VerificationCodeTemplate = verificationCodeTemplate
	mailSvc, err := mail.NewService(clientFactory.MailClient())
	if err != nil {
		common.FatalLog("初始化邮箱验证码服务失败: " + err.Error())
		return
	}

	// statsService 用于启动后台清理协程
	statsSvc := statsApp.NewService()
	statsHandler := statsInterfaces.NewHandler(statsSvc)

	canteenSvc := canteenApp.NewService()
	canteenHandler := canteenInterfaces.NewHandler(canteenSvc)

	librarySvc := libApp.NewService()
	libraryHandler := libInterfaces.NewHandler(librarySvc)

	// userSvc 依赖 mailSvc 和 recorder
	userSvc := userApp.NewService(recorder, mailSvc)
	userHandler := userInterfaces.NewHandler(userSvc, mailSvc, dormSvc, jwxtSvc, vpnCasSvc)

	commentSvc := commentApp.NewService()
	commentHandler := commentInterfaces.NewHandler(commentSvc)

	notificationSvc := notificationApp.NewService()
	notificationHandler := notificationInterfaces.NewHandler(notificationSvc)

	// ---------- 后台清理协程 ----------

	shutdown := make(chan struct{})
	defer close(shutdown)

	common.Go(func() { statsSvc.StartCleanup(shutdown) })
	common.Go(func() { userSvc.StartAuthTokenCleanup(shutdown) })

	// ---------- 定时任务调度器 ----------

	taskHandler := schedulerInterfaces.NewHandler(nil)

	if config.SchedulerEnabled() {
		sch := schedulerApp.NewScheduler(electricitySvc, jwxtSvc, clientFactory.MailClient())
		if err := sch.SetElectricityTemplate(lowElectricityTemplate); err != nil {
			common.SysError(err.Error())
		}
		if err := sch.SetGradeTemplate(gradeUpdateTemplate); err != nil {
			common.SysError(err.Error())
		}
		schedulerInterfaces.SetGlobalScheduler(sch)
		taskHandler = schedulerInterfaces.NewHandler(sch)
		common.Go(func() { sch.Start(context.Background()) })
	}

	// ---------- 路由注册 ----------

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
		NotificationHandler: notificationHandler,
		CommentHandler:      commentHandler,
		TaskHandler:         taskHandler,
		AdminFS:             adminBuildFS,
		AdminIndexPage:      adminIndexPage,
	})

	// HTTP Server
	port := config.ServerPort()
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
	storageRedis.CloseRedis()

	common.SysLog("HTTP 服务器已安全关闭")
}

func InitResources() error {
	if err := config.Init(); err != nil {
		return err
	}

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

	if config.DebugEnabled() {
		generateSwaggerDocs()
	}

	logger.SetupLogger()

	if err := database.InitDB(); err != nil {
		common.FatalLog("初始化数据库失败: " + err.Error())
		return err
	}

	if err := storageRedis.InitRedis(); err != nil {
		return err
	}

	common.InitWeChatConfig()

	return nil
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
