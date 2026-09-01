package logger

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/pkg/gopool"
	"net"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	loggerINFO  = "INFO"
	loggerWarn  = "WARN"
	loggerError = "ERR"
	loggerDebug = "DEBUG"

	// logTypeSystem 系统日志在 operation_logs 表中的 Type 值（与 service.OpType 共用命名空间）
	logTypeSystem = 9
)

const maxLogCount = 1000000

var logCount atomic.Int64
var setupLogLock sync.Mutex
var currentLogPath string
var currentLogPathMu sync.RWMutex
var currentLogFile *os.File

// LogWriterMu 保护 gin.DefaultWriter/gin.DefaultErrorWriter 的并发访问
// 在日志文件轮换期间。通过writers读/写时获取RLock，
// 在交换写入器和关闭旧文件时获取锁。
var LogWriterMu sync.RWMutex

func GetCurrentLogPath() string {
	currentLogPathMu.RLock()
	defer currentLogPathMu.RUnlock()
	return currentLogPath
}

var globalLogDir string
var globalDebug bool

func init() {
	// 注入协程池 panic 处理器。
	// panic 输出保持原 common/gopoolpi 行为（写入 gin 错误流）。
	gopool.SetPanicHandler(func(_ context.Context, i interface{}) {
		SysError(fmt.Sprintf("panic in gopoolpi: %v", i))
	})
}

// SetupLogger 初始化日志系统。
// logDir 为日志文件目录，debug 控制是否输出调试日志。
func SetupLogger(logDir string, debug bool) {
	globalLogDir = logDir
	globalDebug = debug

	if logDir != "" {
		ok := setupLogLock.TryLock()
		if !ok {
			log.Println("安装日志已经在工作")
			return
		}
		defer setupLogLock.Unlock()

		logPath := filepath.Join(logDir, fmt.Sprintf("ahut-%s.log", time.Now().Format("20060102150405")))
		fd, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			log.Fatal("无法打开日志文件")
		}
		currentLogPathMu.Lock()
		oldFile := currentLogFile
		currentLogPath = logPath
		currentLogFile = fd
		currentLogPathMu.Unlock()

		LogWriterMu.Lock()
		gin.DefaultWriter = io.MultiWriter(os.Stdout, fd)
		gin.DefaultErrorWriter = io.MultiWriter(os.Stderr, fd)
		if oldFile != nil {
			_ = oldFile.Close()
		}
		LogWriterMu.Unlock()
	}
}

func LogInfo(ctx context.Context, msg string) {
	logHelper(ctx, loggerINFO, msg)
}

func LogWarn(ctx context.Context, msg string) {
	logHelper(ctx, loggerWarn, msg)
}

func LogError(ctx context.Context, msg string) {
	logHelper(ctx, loggerError, msg)
}

func LogDebug(ctx context.Context, msg string, args ...any) {
	if globalDebug {
		if len(args) > 0 {
			msg = fmt.Sprintf(msg, args...)
		}
		logHelper(ctx, loggerDebug, msg)
	}
}

func logHelper(ctx context.Context, level string, msg string) {
	var id any = "SYSTEM"
	if ctx != nil {
		if requestID := ctx.Value(constants.RequestIdContextKey); requestID != nil {
			id = requestID
		}
	}
	now := time.Now()
	LogWriterMu.RLock()
	writer := gin.DefaultErrorWriter
	if level == loggerINFO {
		writer = gin.DefaultWriter
	}
	_, _ = fmt.Fprintf(writer, "[%s] %v | %s | %s \n", level, now.Format("2006/01/02 - 15:04:05"), id, msg)
	LogWriterMu.RUnlock()

	// WARN 和 ERROR 级别日志异步写入数据库（复用现有缓冲通道，不阻塞调用方）
	if level == loggerWarn || level == loggerError {
		success := 1
		var errMsg *string
		if level == loggerError {
			success = 0
			errMsg = &msg
		}
		Push(OperationLogEntry{
			UserID:       "system",
			Type:         logTypeSystem,
			Action:       level,
			Detail:       msg,
			Success:      success,
			ErrorMessage: errMsg,
		})
	}

	// 日志行数达到阈值后轮转日志文件
	// 将加锁和轮转都放在 goroutine 内部，避免调用方持有锁跨 goroutine 阻塞。
	if cnt := logCount.Add(1); cnt > maxLogCount {
		gopool.Go(func() {
			if setupLogLock.TryLock() {
				defer setupLogLock.Unlock()
				logCount.Store(0)
				SetupLogger(globalLogDir, globalDebug)
			}
		})
	}
}

// ---- 以下从 common/sys_log.go 迁入（日志基础设施） ----

func SysLog(s string) {
	t := time.Now()
	LogWriterMu.RLock()
	_, _ = fmt.Fprintf(gin.DefaultWriter, "[SYS] %v | %s \n", t.Format("2006/01/02 - 15:04:05"), s)
	LogWriterMu.RUnlock()
}

func SysError(s string) {
	t := time.Now()
	LogWriterMu.RLock()
	_, _ = fmt.Fprintf(gin.DefaultErrorWriter, "[SYS] %v | %s \n", t.Format("2006/01/02 - 15:04:05"), s)
	LogWriterMu.RUnlock()
}

func FatalLog(v ...any) {
	t := time.Now()
	LogWriterMu.RLock()
	_, _ = fmt.Fprintf(gin.DefaultErrorWriter, "[FATAL] %v | %v \n", t.Format("2006/01/02 - 15:04:05"), v)
	LogWriterMu.RUnlock()
	// 使用 panic 而非 os.Exit(1)，确保 defer 链被执行
	panic(fmt.Sprint(v...))
}

func LogStartupSuccess(startTime time.Time, port string) {
	duration := time.Since(startTime)
	durationMs := duration.Milliseconds()

	networkIps := getNetworkIps()

	LogWriterMu.RLock()
	defer LogWriterMu.RUnlock()

	fmt.Fprintf(gin.DefaultWriter, "\n")
	fmt.Fprintf(gin.DefaultWriter, "  \033[32m%s %s\033[0m  ready in %d ms\n", constants.SYSTEM_NAME, constants.APP_VERSION, durationMs)
	fmt.Fprintf(gin.DefaultWriter, "\n")

	if !isRunningInContainer() {
		fmt.Fprintf(gin.DefaultWriter, "  ➜  \033[1mLocal:\033[0m   http://localhost:%s/\n", port)
	}

	for _, ip := range networkIps {
		fmt.Fprintf(gin.DefaultWriter, "  ➜  \033[1mNetwork:\033[0m http://%s:%s/\n", ip, port)
	}

	fmt.Fprintf(gin.DefaultWriter, "\n")
}

func getNetworkIps() []string {
	var ips []string
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return ips
	}
	for _, a := range addrs {
		if ipNet, ok := a.(*net.IPNet); ok && !ipNet.IP.IsLoopback() {
			if ipv4 := ipNet.IP.To4(); ipv4 != nil && ipv4.IsPrivate() {
				ips = append(ips, ipv4.String())
			}
		}
	}
	return ips
}

func isRunningInContainer() bool {
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return true
	}
	if os.Getenv("KUBERNETES_SERVICE_HOST") != "" {
		return true
	}
	if data, err := os.ReadFile("/proc/1/cgroup"); err == nil {
		content := string(data)
		return strings.Contains(content, "docker") || strings.Contains(content, "kubepods")
	}
	return false
}
