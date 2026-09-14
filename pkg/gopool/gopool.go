package gopool

import (
	"context"
	"log"
	"sync/atomic"

	"github.com/bytedance/gopkg/util/gopool"
)

const maxPoolSize = 10000

// maxPendingTasks 未完成任务数上限。
// 依赖池只限制 worker 数，任务链表本身无上限（CtxGo 不阻塞也不拒绝）：
// 调用方持续投递而 worker 持续繁忙时积压只增不减。超过上限后拒绝本次任务，
// 避免无界内存增长——所有调用点都是 best-effort（日志/采样/轮转），丢弃安全。
var maxPendingTasks int64 = 20000

var backgroundPool gopool.Pool

// pendingTasks 已投递未完成的任务数。
var pendingTasks atomic.Int64

// panicHandler 协程 panic 处理器，由 pkg/logger 初始化时注入。
var panicHandler func(ctx context.Context, i any)

func init() {
	backgroundPool = gopool.NewPool("gopoolpi.background", maxPoolSize, gopool.NewConfig())
	backgroundPool.SetPanicHandler(func(ctx context.Context, i interface{}) {
		if panicHandler != nil {
			panicHandler(ctx, i)
			return
		}
		log.Printf("panic in gopool: %v", i)
	})
}

// SetPanicHandler 注入协程池 panic 处理器。应在首次 Go/CtxGo 前调用。
func SetPanicHandler(h func(ctx context.Context, i interface{})) {
	panicHandler = h
}

// Go 在后台协程池中执行函数，替代 raw go func()。
//
// 刻意不转发到 CtxGo：否则所有无 ctx 的调用链（如日志 SysLog → maybeRotate → Go）
// 都会经过一个接收 context 的函数，被 contextcheck 判为「丢掉 ctx」，
// 从而把整仓的日志调用变成误报。两条路径各自持配额，互不转发。
func Go(f func()) {
	if !acquireSlot() {
		return
	}
	backgroundPool.Go(func() {
		defer releaseSlot()
		f()
	})
}

// CtxGo 在后台协程池中执行函数，支持 context 传递。
func CtxGo(ctx context.Context, f func()) {
	if !acquireSlot() {
		return
	}
	backgroundPool.CtxGo(ctx, func() {
		defer releaseSlot()
		f()
	})
}

// acquireSlot 占用一个任务配额；已满则丢弃本次任务并返回 false。
// 所有调用点都是 best-effort（日志/采样/轮转），丢弃安全。
func acquireSlot() bool {
	if pendingTasks.Add(1) > maxPendingTasks {
		pendingTasks.Add(-1)
		log.Printf("gopool: 待处理任务超过上限 %d，丢弃本次任务", maxPendingTasks)
		return false
	}
	return true
}

// releaseSlot 释放任务配额。
func releaseSlot() {
	pendingTasks.Add(-1)
}
