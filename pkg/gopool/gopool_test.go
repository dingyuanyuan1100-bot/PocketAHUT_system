package gopool

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// withTokens 把并发配额替换为指定容量，测试结束后还原。
func withTokens(t *testing.T, capacity int) {
	t.Helper()
	old := tokens
	tokens = make(chan struct{}, capacity)
	t.Cleanup(func() { tokens = old })
}

// TestGoRunsTaskAndReleasesSlot 正常投递的任务被执行，且执行完归还配额。
func TestGoRunsTaskAndReleasesSlot(t *testing.T) {
	withTokens(t, 1)

	ran := make(chan struct{})
	Go(func() { close(ran) })

	select {
	case <-ran:
	case <-time.After(2 * time.Second):
		t.Fatal("任务未在预期时间内执行")
	}
	require.Eventually(t, func() bool { return len(tokens) == 0 }, time.Second, 5*time.Millisecond,
		"任务结束后应归还配额")
}

// TestGoRejectsWhenInFlightExceedsLimit 在飞任务达上限时拒绝投递，而非无界积压或阻塞调用方。
func TestGoRejectsWhenInFlightExceedsLimit(t *testing.T) {
	withTokens(t, 2)

	release := make(chan struct{})
	var started sync.WaitGroup
	started.Add(2)
	for range 2 {
		Go(func() {
			started.Done()
			<-release
		})
	}
	started.Wait()

	rejected := make(chan struct{}, 1)
	Go(func() { rejected <- struct{}{} })

	select {
	case <-rejected:
		t.Fatal("配额已满时不应执行新任务")
	case <-time.After(100 * time.Millisecond):
	}

	close(release)
	require.Eventually(t, func() bool { return len(tokens) == 0 }, 2*time.Second, 5*time.Millisecond,
		"被拒绝的任务不应占用配额")
}

// TestGoReportsRejection 配额已满时投递返回 false，调用方据此回滚自己占用的配额。
// 回归：丢弃任务时调用方的 WaitGroup/信号量永不回滚 → 永久挂起。
func TestGoReportsRejection(t *testing.T) {
	withTokens(t, 1)

	release := make(chan struct{})
	started := make(chan struct{})
	require.True(t, Go(func() { close(started); <-release }), "配额充足时投递应成功")
	<-started

	require.False(t, Go(func() { t.Error("配额已满时不得执行任务") }), "配额已满时投递应被拒绝")

	close(release)
	require.Eventually(t, func() bool { return len(tokens) == 0 }, 2*time.Second, 5*time.Millisecond,
		"被拒绝的任务不应占用配额")
}

// TestSetPanicHandlerConcurrentWithGo 注入处理器与投递任务并发时不得构成数据竞争。
// 回归：panicHandler 原为裸变量读写，与 pkg/logger 的 init 顺序构成未同步的共享写。
func TestSetPanicHandlerConcurrentWithGo(t *testing.T) {
	withTokens(t, 8)
	t.Cleanup(func() { SetPanicHandler(nil) })

	var wg sync.WaitGroup
	for range 50 {
		wg.Add(2)
		go func() {
			defer wg.Done()
			SetPanicHandler(func(any) {})
		}()
		go func() {
			defer wg.Done()
			Go(func() {})
		}()
	}
	wg.Wait()
}

// TestGoInvokesPanicHandlerAndReleasesSlot panic 被处理器接管，且仍归还配额。
func TestGoInvokesPanicHandlerAndReleasesSlot(t *testing.T) {
	withTokens(t, 1)

	panicked := make(chan any, 1)
	SetPanicHandler(func(i any) { panicked <- i })
	t.Cleanup(func() { SetPanicHandler(nil) })

	Go(func() { panic("boom") })

	select {
	case got := <-panicked:
		require.Equal(t, "boom", got)
	case <-time.After(2 * time.Second):
		t.Fatal("panic 未被处理器接管")
	}
	require.Eventually(t, func() bool { return len(tokens) == 0 }, time.Second, 5*time.Millisecond,
		"panic 的任务也应归还配额")
}
