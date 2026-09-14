package di

import (
	"context"
	"sync"
)

// BackgroundWorkers 后台循环退出登记表。
//
// 长期后台循环由不同模块各自启动（perf flush、定时调度器、日志清理、refresh token 清理），
// 但关闭时必须统一等待：否则「优雅关闭」的语义不完整——清理/落库可能写到一半被进程杀掉。
// 新增后台循环时：启动处调用 Register 登记退出信号，不要各自在 main 里写等待逻辑。
//
// 并发语义：Register 与 WaitAll 可并发调用；已关闭的信号在登记后立即视为已退出。
type BackgroundWorkers struct {
	mu    sync.Mutex
	names []string
	dones []<-chan struct{}
}

// NewBackgroundWorkers 创建空的登记表。
func NewBackgroundWorkers() *BackgroundWorkers {
	return &BackgroundWorkers{}
}

// Register 登记一个后台循环的退出信号。name 仅用于超时诊断。
func (w *BackgroundWorkers) Register(name string, done <-chan struct{}) {
	if done == nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.names = append(w.names, name)
	w.dones = append(w.dones, done)
}

// Len 返回已登记的后台循环数（诊断/测试用）。
func (w *BackgroundWorkers) Len() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.dones)
}

// WaitAll 等待全部已登记循环退出；ctx 到期时返回仍未退出的循环名称。
// 超时后残留的等待协程会随进程退出结束（不再需要它们的信号）。
func (w *BackgroundWorkers) WaitAll(ctx context.Context) []string {
	names, dones := w.snapshot()
	if len(dones) == 0 {
		return nil
	}

	var wg sync.WaitGroup
	for _, done := range dones {
		wg.Add(1)
		go func(d <-chan struct{}) {
			defer wg.Done()
			<-d
		}(done)
	}
	allDone := make(chan struct{})
	go func() {
		wg.Wait()
		close(allDone)
	}()

	select {
	case <-allDone:
		return nil
	case <-ctx.Done():
		return pendingWorkers(names, dones)
	}
}

// snapshot 复制一份登记内容，避免等待期间持锁。
func (w *BackgroundWorkers) snapshot() ([]string, []<-chan struct{}) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]string(nil), w.names...), append([]<-chan struct{}(nil), w.dones...)
}

// pendingWorkers 返回仍未退出的循环名称。
func pendingWorkers(names []string, dones []<-chan struct{}) []string {
	var pending []string
	for i, done := range dones {
		select {
		case <-done:
		default:
			pending = append(pending, names[i])
		}
	}
	return pending
}
