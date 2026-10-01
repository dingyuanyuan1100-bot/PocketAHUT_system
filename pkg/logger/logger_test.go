package logger

import (
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// TestMaybeRotateReplacesLogFile 日志行数达阈值后必须真正轮转日志文件。
// 回归：轮转协程外层先取 setupLogLock，再调用内部同样 TryLock 的 SetupLogger；
// 同一把锁不可重入 → 内层 TryLock 必然失败并提前返回，轮转从未发生（日志文件无上限增长）。
func TestMaybeRotateReplacesLogFile(t *testing.T) {
	prevWriter, prevErrWriter := gin.DefaultWriter, gin.DefaultErrorWriter
	prevDir, prevDebug := globalLogDir, globalDebug
	SetupLogger(t.TempDir(), false)
	t.Cleanup(func() {
		LogWriterMu.Lock()
		gin.DefaultWriter, gin.DefaultErrorWriter = prevWriter, prevErrWriter
		LogWriterMu.Unlock()
		globalLogDir, globalDebug = prevDir, prevDebug
		logCount.Store(0)
		currentLogPathMu.Lock()
		defer currentLogPathMu.Unlock()
		if currentLogFile != nil {
			_ = currentLogFile.Close()
			currentLogFile = nil
		}
	})
	require.NotNil(t, currentLogFile, "SetupLogger 应已打开日志文件")
	before := currentLogFile

	logCount.Store(maxLogCount) // 下一条日志即越过阈值
	SysLog("触发日志轮转")

	require.Eventually(t, func() bool {
		currentLogPathMu.RLock()
		defer currentLogPathMu.RUnlock()
		return currentLogFile != before
	}, 2*time.Second, 10*time.Millisecond, "日志行数达阈值后应轮转日志文件")
}
