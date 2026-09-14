package gopool

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestCtxGoRunsTaskAndReleasesSlot 正常投递的任务被执行且计数回落。
func TestCtxGoRunsTaskAndReleasesSlot(t *testing.T) {
	ran := make(chan struct{})
	Go(func() { close(ran) })

	select {
	case <-ran:
	case <-time.After(2 * time.Second):
		t.Fatal("任务未在预期时间内执行")
	}
	require.Eventually(t, func() bool { return pendingTasks.Load() == 0 }, time.Second, 5*time.Millisecond)
}

// TestCtxGoRejectsWhenPendingExceedsLimit 待处理任务达上限时拒绝投递而非无界积压。
// 回归：依赖池的任务链表无上限（CtxGo 不阻塞也不拒绝），积压只增不减。
func TestCtxGoRejectsWhenPendingExceedsLimit(t *testing.T) {
	oldLimit := maxPendingTasks
	maxPendingTasks = 2
	t.Cleanup(func() {
		maxPendingTasks = oldLimit
		pendingTasks.Store(0)
	})

	release := make(chan struct{})
	var started sync.WaitGroup
	started.Add(2)
	for i := 0; i < 2; i++ {
		CtxGo(context.Background(), func() {
			started.Done()
			<-release
		})
	}
	started.Wait()

	rejected := make(chan struct{}, 1)
	Go(func() { rejected <- struct{}{} })

	select {
	case <-rejected:
		t.Fatal("超过上限时不应执行新任务")
	case <-time.After(100 * time.Millisecond):
	}

	close(release)
	require.Eventually(t, func() bool { return pendingTasks.Load() == 0 }, 2*time.Second, 5*time.Millisecond,
		"被拒绝的任务不应占用配额")
}

// TestCtxGoInvokesPanicHandlerAndReleasesSlot panic 被处理器接管且不占配额。
func TestCtxGoInvokesPanicHandlerAndReleasesSlot(t *testing.T) {
	panicked := make(chan any, 1)
	SetPanicHandler(func(_ context.Context, i any) { panicked <- i })
	t.Cleanup(func() { SetPanicHandler(nil) })

	Go(func() { panic("boom") })

	select {
	case got := <-panicked:
		require.Equal(t, "boom", got)
	case <-time.After(2 * time.Second):
		t.Fatal("panic 未被处理器接管")
	}
	require.Eventually(t, func() bool { return pendingTasks.Load() == 0 }, time.Second, 5*time.Millisecond)
}
