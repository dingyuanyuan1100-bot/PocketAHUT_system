package main

import (
	"context"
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
	"github.com/domye/campus/env"
	"github.com/domye/campus/logger"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/model"
	"github.com/domye/campus/router"
	"github.com/gin-gonic/gin"
)

func main() {
	// 记录启动时间，用于计算启动耗时
	startTime := time.Now()

	// 初始化所有基础资源（.env、数据库、Redis、日志等）
	err := InitResources()
	if err != nil {
		common.FatalLog("加载初始资源错误: " + err.Error())
		return
	}
	common.SysLog("ahut " + common.Version + " started")

	// 非 debug 模式下切换到 Release 模式以提升性能
	if env.GinMode() != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}
	if common.DebugEnabled {
		common.SysLog("以调试模式运行")
	}

	// 创建 Gin 引擎实例（不含默认中间件）
	server := gin.New()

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
	server.Use(middleware.CORS())      // CORS 跨域中间件
	server.Use(middleware.Gzip())      // Gzip 响应压缩
	server.Use(middleware.RequestId()) // 为每个请求生成唯一ID
	server.Use(middleware.PoweredBy()) // 添加响应头 X-Powered-By
	middleware.SetUpLogger(server)     // 访问日志中间件

	clientFactory := client.NewClientFactory(
		// 共享传输层
		&http.Transport{
			MaxIdleConns: 100,
			MaxIdleConnsPerHost: 20,
			IdleConnTimeout: 90 * time.Second,
		},
	)

	// 设置所有路由
	router.SetRouter(server, clientFactory)
	// 获取监听端口：优先使用环境变量 PORT，否则使用配置中的默认端口
	var port = env.ServerPort()
	if port == "" {
		port = strconv.Itoa(*env.Port)
	}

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

	go func() {
		common.SysLog("HTTP 服务器已启动，监听端口 " + port)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			common.FatalLog("启动 HTTP 服务器失败: " + err.Error())
		}
	}()

	<-quit
	common.SysLog("正在关闭 HTTP 服务器...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		common.FatalLog("HTTP 服务器关闭异常: " + err.Error())
	}
	common.SysLog("HTTP 服务器已安全关闭")
}

func InitResources() error {
	// 加载 .env 文件（如果存在）
	loaded, err := env.LoadDotEnv()
	if err != nil {
		return err
	}

	if err := env.Init(); err != nil {
		return err
	}

	if version := env.Version(); version != "" {
		common.Version = version
	}
	if dormTaskID := env.DormTaskID(); dormTaskID != "" {
		common.DormTaskID = dormTaskID
	}
	common.DebugEnabled = env.DebugEnabled()

	if !loaded {
		if common.DebugEnabled {
			common.SysLog("未找到 .env 文件，正在使用默认环境变量。如有需要，请创建一个 .env 文件并设置相关变量。")
		}
	}

	// Debug 模式下自动生成 Swagger 文档
	if common.DebugEnabled {
		generateSwaggerDocs()
	}

	// 初始化日志系统（文件路径、级别、格式等）
	logger.SetupLogger()

	// 初始化主数据库（GORM 自动迁移表结构）
	err = model.InitDB()
	if err != nil {
		common.FatalLog("初始化数据库失败: " + err.Error())
		return err
	}

	// 初始化 Redis 客户端（如果配置了 Redis 地址）
	err = common.InitRedisClient()
	if err != nil {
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
