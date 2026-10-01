package gopool

import (
	"log"
	"sync/atomic"
)

// maxInFlight 并发执行上限；拿不到配额的任务被丢弃而非排队。
const maxInFlight = 10000

// tokens 并发配额。满即拒绝投递，调用方不阻塞。
// 声明为变量而非常量：测试会替换成小容量来验证拒绝路径。
var tokens = make(chan struct{}, maxInFlight)

// panicHandler 协程 panic 处理器，由 pkg/logger 初始化时注入。
// 不带 context：Go 的调用链本身无 ctx（如日志路径），塞一个 Background 进处理器
// 会让 contextcheck 把整仓日志调用误判为「丢掉 ctx」。
// 用原子指针：注入发生在 init 期，可能与已启动的协程并发。不变量：指针为 nil
// 或指向非 nil 函数。
var panicHandler atomic.Pointer[func(any)]

// SetPanicHandler 注入协程 panic 处理器。应在首次 Go 前调用；传 nil 清除。
func SetPanicHandler(h func(i interface{})) {
	if h == nil {
		panicHandler.Store(nil)
		return
	}
	panicHandler.Store(&h)
}

// Go 在后台协程中执行函数，替代 raw go func()。
//
// 并发上限由 tokens 控制：配额满时丢弃本次任务并返回 false，**不阻塞调用方**。
// 返回 false 表示闭包不会执行，调用方必须回滚自己为本次投递预先占用的配额
// （WaitGroup / 信号量 / 计数器），否则该配额永不复位。
func Go(f func()) bool {
	slots := tokens // 快照：goroutine 归还配额时不再读全局变量
	select {
	case slots <- struct{}{}:
	default:
		log.Printf("gopool: 并发已达上限 %d，丢弃本次任务", maxInFlight)
		return false
	}
	go func() {
		defer func() { <-slots }()
		defer recoverTask()
		f()
	}()
	return true
}

// recoverTask 接管协程内 panic；未注入处理器时回落到标准日志。
func recoverTask() {
	r := recover()
	if r == nil {
		return
	}
	if h := panicHandler.Load(); h != nil {
		(*h)(r)
		return
	}
	log.Printf("panic in gopool: %v", r)
}
