package logger

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/pkg/gopool"
	"github.com/gin-gonic/gin"
)

const maxLogCount = 1000000

var logCount atomic.Int64
var setupLogLock sync.Mutex
var currentLogPathMu sync.RWMutex
var currentLogFile *os.File

// LogWriterMu 保护 gin.DefaultWriter/gin.DefaultErrorWriter 的并发访问
// 在日志文件轮换期间。通过writers读/写时获取RLock，
// 在交换写入器和关闭旧文件时获取锁。
var LogWriterMu sync.RWMutex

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
			//nolint:gocritic // 有意 fail-fast：日志目录不可写属致命配置错误，进程即将退出，无需释放 setupLogLock
			log.Fatal("无法打开日志文件")
		}
		currentLogPathMu.Lock()
		oldFile := currentLogFile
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

// ---- 以下从 common/sys_log.go 迁入（日志基础设施） ----

// SysLog 输出系统信息日志（写入 stdout 与日志文件）。
// ponytail: 直接 Write 替代 fmt.Fprintf，省去 interface boxing + reflect 分配
func SysLog(s string) {
	LogWriterMu.RLock()
	ts := time.Now().Format("2006/01/02 - 15:04:05")
	_, _ = io.WriteString(gin.DefaultWriter, "[SYS] ")
	_, _ = io.WriteString(gin.DefaultWriter, ts)
	_, _ = io.WriteString(gin.DefaultWriter, " | ")
	_, _ = io.WriteString(gin.DefaultWriter, s)
	_, _ = io.WriteString(gin.DefaultWriter, "\n")
	LogWriterMu.RUnlock()
	maybeRotate()
}

// SysError 输出系统错误日志（写入 stderr 与日志文件）。
func SysError(s string) {
	LogWriterMu.RLock()
	ts := time.Now().Format("2006/01/02 - 15:04:05")
	_, _ = io.WriteString(gin.DefaultErrorWriter, "[SYS] ")
	_, _ = io.WriteString(gin.DefaultErrorWriter, ts)
	_, _ = io.WriteString(gin.DefaultErrorWriter, " | ")
	_, _ = io.WriteString(gin.DefaultErrorWriter, s)
	_, _ = io.WriteString(gin.DefaultErrorWriter, "\n")
	LogWriterMu.RUnlock()
	maybeRotate()
}

// maybeRotate 日志行数达到阈值后轮转日志文件。
// 将加锁和轮转都放在 goroutine 内部，避免调用方持有锁跨 goroutine 阻塞。
func maybeRotate() {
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

func FatalLog(v ...any) {
	LogWriterMu.RLock()
	ts := time.Now().Format("2006/01/02 - 15:04:05")
	_, _ = io.WriteString(gin.DefaultErrorWriter, "[FATAL] ")
	_, _ = io.WriteString(gin.DefaultErrorWriter, ts)
	_, _ = io.WriteString(gin.DefaultErrorWriter, " | ")
	_, _ = io.WriteString(gin.DefaultErrorWriter, fmt.Sprint(v...))
	_, _ = io.WriteString(gin.DefaultErrorWriter, "\n")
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
	fmt.Fprintf(gin.DefaultWriter, "  \033[32m%s %s\033[0m  ready in %d ms\n", constants.SystemName, constants.AppVersion, durationMs)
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
