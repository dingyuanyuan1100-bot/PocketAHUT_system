package logger

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

// fakeSink 测试用持久化 sink，记录收到的条目。
type fakeSink struct {
	mu        sync.Mutex
	opLogs    []OperationLogEntry
	loginLogs []LoginLogEntry
}

func (f *fakeSink) BatchCreateOperationLogs(entries []OperationLogEntry) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.opLogs = append(f.opLogs, entries...)
	return nil
}

func (f *fakeSink) BatchCreateLoginLogs(entries []LoginLogEntry) error {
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

// TestLoggerWorker_ConsumesOperationLog 验证 worker 消费 OperationLogEntry 并写入 sink。
// 回归：此前业务侧推送 gorm model（logDB.OperationLog）导致 type switch 不匹配被静默丢弃。
func TestLoggerWorker_ConsumesOperationLog(t *testing.T) {
	sink := &fakeSink{}
	l := NewLogger(sink)

	for i := 0; i < 10; i++ {
		l.Push(OperationLogEntry{UserID: "u1", Action: "test"})
	}
	l.Stop() // 触发最终 flush

	ops, logins := sink.counts()
	require.Equal(t, 10, ops, "操作日志应全部写入 sink")
	require.Equal(t, 0, logins)
}

// TestLoggerWorker_ConsumesLoginLog 验证 worker 消费 LoginLogEntry 并写入 sink。
func TestLoggerWorker_ConsumesLoginLog(t *testing.T) {
	sink := &fakeSink{}
	l := NewLogger(sink)

	for i := 0; i < 10; i++ {
		l.Push(LoginLogEntry{UserID: "u1", Username: "alice"})
	}
	l.Stop()

	ops, logins := sink.counts()
	require.Equal(t, 0, ops)
	require.Equal(t, 10, logins, "登录日志应全部写入 sink")
}

// TestLoggerWorker_IgnoresUnknownType 验证未知类型被忽略且不 panic、不影响已知类型。
func TestLoggerWorker_IgnoresUnknownType(t *testing.T) {
	sink := &fakeSink{}
	l := NewLogger(sink)

	l.Push("unknown-type")                  // 非 DTO 类型
	l.Push(OperationLogEntry{Action: "ok"}) // 已知类型

	l.Stop()

	ops, logins := sink.counts()
	require.Equal(t, 1, ops, "未知类型应被忽略，已知类型仍写入")
	require.Equal(t, 0, logins)
}

func TestLoggerStopIsIdempotent(t *testing.T) {
	log := NewLogger(nil)

	log.Stop()
	log.Stop()
}
