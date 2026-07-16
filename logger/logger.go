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

	"github.com/domye/campus/common"
	"github.com/domye/campus/pkg/constants"
	logDB "github.com/domye/campus/storage/database/log"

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
var setupLogWorking atomic.Bool
var currentLogPath string
var currentLogPathMu sync.RWMutex
var currentLogFile *os.File

func GetCurrentLogPath() string {
	currentLogPathMu.RLock()
	defer currentLogPathMu.RUnlock()
	return currentLogPath
}

var globalLogDir string
var globalDebug bool

// SetupLogger 初始化日志系统。
// logDir 为日志文件目录，debug 控制是否输出调试日志。
func SetupLogger(logDir string, debug bool) {
	globalLogDir = logDir
	globalDebug = debug

	defer func() {
		setupLogWorking.Store(false)
	}()
	if logDir != "" {
		ok := setupLogLock.TryLock()
		if !ok {
			log.Println("安装日志已经在工作")
			return
		}
		defer func() {
			setupLogLock.Unlock()
		}()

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

		common.LogWriterMu.Lock()
		gin.DefaultWriter = io.MultiWriter(os.Stdout, fd)
		gin.DefaultErrorWriter = io.MultiWriter(os.Stderr, fd)
		if oldFile != nil {
			_ = oldFile.Close()
		}
		common.LogWriterMu.Unlock()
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
	common.LogWriterMu.RLock()
	writer := gin.DefaultErrorWriter
	if level == loggerINFO {
		writer = gin.DefaultWriter
	}
	_, _ = fmt.Fprintf(writer, "[%s] %v | %s | %s \n", level, now.Format("2006/01/02 - 15:04:05"), id, msg)
	common.LogWriterMu.RUnlock()

	// WARN 和 ERROR 级别日志异步写入数据库（复用现有缓冲通道，不阻塞调用方）
	if level == loggerWarn || level == loggerError {
		success := 1
		var errMsg *string
		if level == loggerError {
			success = 0
			errMsg = &msg
		}
		Push(logDB.OperationLog{
			UserID:       "system",
			Type:         logTypeSystem,
			Action:       level,
			Detail:       msg,
			Success:      success,
			ErrorMessage: errMsg,
		})
	}

	// 日志行数达到阈值后轮转日志文件（近似计数，无需精确同步）
	cnt := logCount.Add(1)
	if cnt > maxLogCount && !setupLogWorking.Load() {
		logCount.Store(0)
		setupLogWorking.Store(true)
		common.Go(func() { SetupLogger(globalLogDir, globalDebug) })
	}
}
