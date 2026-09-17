package application

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/domye/campus/internal/shared/oplog"
	"github.com/domye/campus/internal/status/domain"
	logDB "github.com/domye/campus/storage/database/log"
	"github.com/stretchr/testify/require"
)

// stubLogRepo 可配置的日志仓库替身，记录清理调用次数。
type stubLogRepo struct {
	loginLogs        []logDB.LoginLog
	loginN           int64
	loginErr         error
	opLogs           []logDB.OperationLog
	opN              int64
	opErr            error
	deleteErr        error
	deleteTableCalls atomic.Int64
	deleteTypeCalls  atomic.Int64
}

func (s *stubLogRepo) ListLoginLogs(_ context.Context, _ logDB.LoginLogFilter, _, _ int) (int64, []logDB.LoginLog, error) {
	return s.loginN, s.loginLogs, s.loginErr
}
func (s *stubLogRepo) ListOperationLogs(_ context.Context, _ logDB.OperationLogFilter, _, _ int) (int64, []logDB.OperationLog, error) {
	return s.opN, s.opLogs, s.opErr
}
func (s *stubLogRepo) BatchDeleteTable(context.Context, string, time.Time) error {
	s.deleteTableCalls.Add(1)
	return s.deleteErr
}
func (s *stubLogRepo) BatchDeleteByType(context.Context, string, int, time.Time) error {
	s.deleteTypeCalls.Add(1)
	return s.deleteErr
}

var _ logDB.LogRepoInterface = (*stubLogRepo)(nil)

func newStatusService(repo *stubLogRepo) *Service {
	return NewService(repo)
}

func TestGetLoginLogs_Success(t *testing.T) {
	reason := "密码错误"
	now := time.Now()
	repo := &stubLogRepo{
		loginN: 2,
		loginLogs: []logDB.LoginLog{
			{ID: 1, UserID: "u1", Username: "alice", IP: "1.2.3.4", UserAgent: "UA", Type: oplog.LoginTypePassword, Success: 1, CreatedAt: now},
			{ID: 2, UserID: "u2", Username: "bob", Type: oplog.LoginTypeWeChat, Success: 0, FailReason: &reason, CreatedAt: now},
		},
	}
	svc := newStatusService(repo)

	got, err := svc.GetLoginLogs(context.Background(), &domain.LoginLogQuery{Page: 1, Size: 10})
	require.NoError(t, err)
	require.Equal(t, int64(2), got.Total)
	rows, ok := got.Rows.([]domain.LoginLogRow)
	require.True(t, ok)
	require.Len(t, rows, 2)
	require.Equal(t, "alice", rows[0].Username)
	require.Equal(t, "密码错误", rows[1].FailReason)
	require.NotEmpty(t, rows[0].CreatedAt, "时间应以 RFC3339 输出")
}

func TestGetLoginLogs_NilFailReason(t *testing.T) {
	now := time.Now()
	repo := &stubLogRepo{
		loginN:    1,
		loginLogs: []logDB.LoginLog{{ID: 1, UserID: "u1", Success: 1, CreatedAt: now}},
	}
	svc := newStatusService(repo)

	got, err := svc.GetLoginLogs(context.Background(), &domain.LoginLogQuery{})
	require.NoError(t, err)
	rows := got.Rows.([]domain.LoginLogRow)
	require.Equal(t, "", rows[0].FailReason, "无失败原因时输出空串")
}

func TestGetLoginLogs_DBError(t *testing.T) {
	repo := &stubLogRepo{loginErr: errors.New("db down")}
	svc := newStatusService(repo)

	_, err := svc.GetLoginLogs(context.Background(), &domain.LoginLogQuery{})
	require.EqualError(t, err, "db down")
}

func TestGetLoginLogs_EmptyRows(t *testing.T) {
	repo := &stubLogRepo{loginN: 0, loginLogs: nil}
	svc := newStatusService(repo)

	got, err := svc.GetLoginLogs(context.Background(), &domain.LoginLogQuery{})
	require.NoError(t, err)
	require.IsType(t, []domain.LoginLogRow{}, got.Rows, "空结果应输出空切片而非 nil")
}

func TestGetOperationLogs_Success(t *testing.T) {
	errMsg := "超时"
	now := time.Now()
	repo := &stubLogRepo{
		opN: 1,
		opLogs: []logDB.OperationLog{
			{ID: 1, UserID: "u1", Username: "alice", Action: "create", Success: 0, ErrorMessage: &errMsg, CreatedAt: now},
		},
	}
	svc := newStatusService(repo)

	got, err := svc.GetOperationLogs(context.Background(), &domain.OperationLogQuery{})
	require.NoError(t, err)
	require.Equal(t, int64(1), got.Total)
	rows := got.Rows.([]domain.OperationLogRow)
	require.Equal(t, "create", rows[0].Action)
	require.Equal(t, "超时", rows[0].ErrorMessage)
}

func TestGetOperationLogs_DBError(t *testing.T) {
	repo := &stubLogRepo{opErr: errors.New("db down")}
	svc := newStatusService(repo)

	_, err := svc.GetOperationLogs(context.Background(), &domain.OperationLogQuery{})
	require.EqualError(t, err, "db down")
}

// TestDoCleanup 清理协程会调用两类表删除与监控错误类型删除。
func TestDoCleanup(t *testing.T) {
	repo := &stubLogRepo{}
	svc := newStatusService(repo)

	svc.doCleanup()

	require.Equal(t, int64(2), repo.deleteTableCalls.Load(), "login_logs 与 operation_logs 各删一次")
	require.Equal(t, int64(1), repo.deleteTypeCalls.Load(), "监控错误日志按类型删一次")
}

// TestDoCleanup_DeleteError 删除失败仅记录日志，不影响后续清理。
func TestDoCleanup_DeleteError(t *testing.T) {
	repo := &stubLogRepo{deleteErr: errors.New("db down")}
	svc := newStatusService(repo)

	svc.doCleanup() // 不应 panic
	require.Equal(t, int64(2), repo.deleteTableCalls.Load())
	require.Equal(t, int64(1), repo.deleteTypeCalls.Load())
}

// TestStartCleanup_Shutdown 收到关闭信号后立即退出，不阻塞。
func TestStartCleanup_Shutdown(t *testing.T) {
	repo := &stubLogRepo{}
	svc := newStatusService(repo)

	shutdown := make(chan struct{})
	close(shutdown)

	done := make(chan struct{})
	go func() {
		svc.StartCleanup(shutdown)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("StartCleanup 收到关闭信号后未及时退出")
	}
	require.Equal(t, int64(2), repo.deleteTableCalls.Load(), "启动即执行一次清理")
}
