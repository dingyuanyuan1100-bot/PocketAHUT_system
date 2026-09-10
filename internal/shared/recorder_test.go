package shared

import (
	"errors"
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
	logger.SetLogRepo(sink)

	r := NewRecorder()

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
	logger.Stop() // 触发最终 flush

	ops, logins := sink.counts()
	require.Equal(t, 1, logins, "登录日志应写入 sink")
	require.Equal(t, 1, ops, "操作日志应写入 sink")
}

// captureRecorder 捕获传入 RecordLogin 的参数。
type captureRecorder struct{ calls []LoginParams }

func (c *captureRecorder) RecordLogin(p *LoginParams) { c.calls = append(c.calls, *p) }
func (c *captureRecorder) RecordOp(*OpParams)         {}

func TestRecordLoginResult(t *testing.T) {
	rec := &captureRecorder{}

	RecordLoginResult(rec, LoginParams{UserID: "1", LoginType: LoginTypeJwxt}, nil)
	RecordLoginResult(rec, LoginParams{UserID: "2", LoginType: LoginTypeJwxt}, errors.New("bad creds"))
	RecordLoginResult(rec, LoginParams{UserID: "3", LoginType: LoginTypeJwxt, FailReason: "验证码错误或已过期"}, errors.New("raw db noise"))

	require.Len(t, rec.calls, 3)
	require.Equal(t, 1, rec.calls[0].Success)
	require.Empty(t, rec.calls[0].FailReason, "成功不得残留 FailReason")

	require.Equal(t, 0, rec.calls[1].Success)
	require.Equal(t, "bad creds", rec.calls[1].FailReason)

	require.Equal(t, 0, rec.calls[2].Success)
	require.Equal(t, "验证码错误或已过期", rec.calls[2].FailReason, "显式 FailReason 优先于 err 文本")
}
