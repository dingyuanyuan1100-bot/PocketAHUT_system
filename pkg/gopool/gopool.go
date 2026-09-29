package gopool

import (
	"log"
)

// maxInFlight 并发执行上限；拿不到配额的任务被丢弃而非排队。
const maxInFlight = 10000

// tokens 并发配额。满即拒绝投递，调用方不阻塞。
// 声明为变量而非常量：测试会替换成小容量来验证拒绝路径。
var tokens = make(chan struct{}, maxInFlight)

// panicHandler 协程 panic 处理器，由 pkg/logger 初始化时注入。
// 不带 context：Go 的调用链本身无 ctx（如日志路径），塞一个 Background 进处理器
// 会让 contextcheck 把整仓日志调用误判为「丢掉 ctx」。
var panicHandler func(i any)

// SetPanicHandler 注入协程 panic 处理器。应在首次 Go 前调用。
func SetPanicHandler(h func(i interface{})) {
	panicHandler = h
}

// Go 在后台协程中执行函数，替代 raw go func()。
//
// 并发上限由 tokens 控制：配额满时丢弃本次任务并记一条日志，**不阻塞调用方**——
func Go(f func()) {
	slots := tokens // 快照：goroutine 归还配额时不再读全局变量
	select {
	case slots <- struct{}{}:
	default:
		log.Printf("gopool: 并发已达上限 %d，丢弃本次任务", maxInFlight)
		return
	}
	go func() {
		defer func() { <-slots }()
		defer recoverTask()
		f()
	}()
}

// recoverTask 接管协程内 panic；未注入处理器时回落到标准日志。
func recoverTask() {
	r := recover()
	if r == nil {
		return
	}
	if panicHandler != nil {
		panicHandler(r)
		return
	}
	log.Printf("panic in gopool: %v", r)
}
