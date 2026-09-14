package application

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestCleanupExpiredRefreshTokensStopsOnCanceledContext 清理循环必须尊重 ctx 上界。
// 回归：此前循环用 context.Background() 且不检查取消，DB 挂起会永久占住清理协程。
func TestCleanupExpiredRefreshTokensStopsOnCanceledContext(t *testing.T) {
	svc, _, _, sessionRepo, _, _, _ := newTestService(t)
	calls := 0
	sessionRepo.onDeleteExpired = func(context.Context, time.Time, int) (int64, error) {
		calls++
		return 1000, nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := svc.cleanupExpiredRefreshTokens(ctx, time.Hour, 1000)

	require.ErrorIs(t, err, context.Canceled)
	require.Zero(t, calls, "已取消的 ctx 不应再发起删除批次")
}

// TestCleanupExpiredRefreshTokensStopsWhenCanceledMidway 满批后若 ctx 被取消，循环应立即退出。
func TestCleanupExpiredRefreshTokensStopsWhenCanceledMidway(t *testing.T) {
	svc, _, _, sessionRepo, _, _, _ := newTestService(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	calls := 0
	sessionRepo.onDeleteExpired = func(context.Context, time.Time, int) (int64, error) {
		calls++
		cancel()
		return 1000, nil // 满批表示「还有更多」，但 ctx 已取消
	}

	err := svc.cleanupExpiredRefreshTokens(ctx, time.Hour, 1000)

	require.ErrorIs(t, err, context.Canceled)
	require.Equal(t, 1, calls, "取消后不得继续下一批")
}

// TestCleanupExpiredRefreshTokensStopsWhenBatchIncomplete 不足一批表示已清理干净，正常返回。
func TestCleanupExpiredRefreshTokensStopsWhenBatchIncomplete(t *testing.T) {
	svc, _, _, sessionRepo, _, _, _ := newTestService(t)
	calls := 0
	sessionRepo.onDeleteExpired = func(context.Context, time.Time, int) (int64, error) {
		calls++
		return 3, nil
	}

	require.NoError(t, svc.cleanupExpiredRefreshTokens(context.Background(), time.Hour, 1000))
	require.Equal(t, 1, calls)
}
