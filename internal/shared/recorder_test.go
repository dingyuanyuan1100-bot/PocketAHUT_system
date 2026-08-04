package shared

import (
	"sync"
	"testing"

	"github.com/domye/campus/pkg/logger"
	"github.com/stretchr/testify/require"
)

// fakeSink 测试用日志持久化 sink。
type fakeSink struct {
	mu        sync.Mutex
	opLogs    []logger.OperationLogEntry
	loginLogs []logger.LoginLogEntry
}

func (f *fakeSink) BatchCreateOperationLogs(entries []logger.OperationLogEntry) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.opLogs = append(f.opLogs, entries...)
	return nil
}

func (f *fakeSink) BatchCreateLoginLogs(entries []logger.LoginLogEntry) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.loginLogs = append(f.loginLogs, entries...)
	return nil
}

func (f *fakeSink) counts() (int, int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.opLogs), len(f.loginLogs)
}

// TestRecorder_PushesLoggerDTO 回归验证：Recorder 推送的必须是 logger DTO，
// 否则 logger worker 的 type switch 不匹配会静默丢弃（日志不落库）。
func TestRecorder_PushesLoggerDTO(t *testing.T) {
	sink := &fakeSink{}
	l := logger.NewLogger(sink)

	r := NewRecorder()
	InjectRecorderLogger(r, l)

	r.RecordLogin(&LoginParams{
		UserID:    "1",
		Username:  "alice",
		IP:        "127.0.0.1",
		LoginType: LoginTypePassword,
		Success:   1,
	})
	r.RecordOp(&OpParams{
		UserID:  "1",
		OpType:  OpTypeUser,
		Action:  "bind",
		Success: 1,
	})
	l.Stop() // 触发最终 flush

	ops, logins := sink.counts()
	require.Equal(t, 1, logins, "登录日志应写入 sink")
	require.Equal(t, 1, ops, "操作日志应写入 sink")
}

// TestRecorder_FallbackGlobalPush 验证未注入 Logger 时回退全局 Push（不 panic）。
func TestRecorder_FallbackGlobalPush(t *testing.T) {
	r := NewRecorder() // 未注入 logger
	require.NotPanics(t, func() {
		r.RecordLogin(&LoginParams{UserID: "1", Success: 1})
		r.RecordOp(&OpParams{UserID: "1", Action: "x"})
	}, "未注入时回退全局 Push 不应 panic")
}
