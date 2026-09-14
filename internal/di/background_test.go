package di

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestWaitAllReturnsWhenAllWorkersExit 全部循环退出后立即返回，无未退出项。
func TestWaitAllReturnsWhenAllWorkersExit(t *testing.T) {
	w := NewBackgroundWorkers()
	doneA, doneB := make(chan struct{}), make(chan struct{})
	w.Register("a", doneA)
	w.Register("b", doneB)
	close(doneA)
	close(doneB)

	require.Nil(t, w.WaitAll(context.Background()))
	require.Equal(t, 2, w.Len())
}

// TestWaitAllReportsPendingOnTimeout 超时后返回仍未退出的循环名称（用于诊断）。
func TestWaitAllReportsPendingOnTimeout(t *testing.T) {
	w := NewBackgroundWorkers()
	done := make(chan struct{})
	w.Register("stuck", done)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	require.Equal(t, []string{"stuck"}, w.WaitAll(ctx))
}

// TestWaitAllWithoutRegistrations 无登记时立即返回，不阻塞关闭流程。
func TestWaitAllWithoutRegistrations(t *testing.T) {
	require.Nil(t, NewBackgroundWorkers().WaitAll(context.Background()))
}

// TestRegisterAfterExitIsImmediatelyDone 已退出的循环后登记仍视为已退出。
func TestRegisterAfterExitIsImmediatelyDone(t *testing.T) {
	w := NewBackgroundWorkers()
	done := make(chan struct{})
	close(done)
	w.Register("late", done)

	require.Nil(t, w.WaitAll(context.Background()))
}

// TestRegisterIgnoresNilChannel 空信号不得进入登记（避免 WaitAll 永久阻塞）。
func TestRegisterIgnoresNilChannel(t *testing.T) {
	w := NewBackgroundWorkers()
	w.Register("nil", nil)
	require.Zero(t, w.Len())
	require.Nil(t, w.WaitAll(context.Background()))
}
