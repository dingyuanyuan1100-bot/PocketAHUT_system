package gopool

import (
	"context"
	"log"
	"sync/atomic"

	"github.com/bytedance/gopkg/util/gopool"
)

const maxPoolSize = 10000

var backgroundPool gopool.Pool

// panicHandler 协程 panic 处理器，由 pkg/logger 初始化时注入。
// 设计原因：gopool 不能反向依赖 logger（否则与 logger→gopool 构成循环依赖），
// 故通过注入点解耦；未注入时降级为标准库 log 输出。
var panicHandler atomic.Value // func(context.Context, interface{})

func init() {
	backgroundPool = gopool.NewPool("gopoolpi.background", maxPoolSize, gopool.NewConfig())
	backgroundPool.SetPanicHandler(func(ctx context.Context, i interface{}) {
		if h, ok := panicHandler.Load().(func(context.Context, interface{})); ok {
			h(ctx, i)
			return
		}
		log.Printf("panic in gopool: %v", i)
	})
}

// SetPanicHandler 注入协程池 panic 处理器。
// 支持并发调用；应在首次 Go/CtxGo 前完成注入以保证完整覆盖。
func SetPanicHandler(h func(ctx context.Context, i interface{})) {
	panicHandler.Store(h)
}

// Go 在后台协程池中执行函数，替代 raw go func()。
// 支持并发调用。
func Go(f func()) {
	backgroundPool.Go(f)
}

// CtxGo 在后台协程池中执行函数，支持 context 传递。
// 支持并发调用。
func CtxGo(ctx context.Context, f func()) {
	backgroundPool.CtxGo(ctx, f)
}
