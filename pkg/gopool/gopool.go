package gopool

import (
	"context"
	"log"

	"github.com/bytedance/gopkg/util/gopool"
)

const maxPoolSize = 10000

var backgroundPool gopool.Pool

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
func Go(f func()) {
	backgroundPool.Go(f)
}

// CtxGo 在后台协程池中执行函数，支持 context 传递。
func CtxGo(ctx context.Context, f func()) {
	backgroundPool.CtxGo(ctx, f)
}
