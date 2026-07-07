package common

import (
	"context"
	"fmt"
	"math"

	"github.com/bytedance/gopkg/util/gopool"
)

var backgroundPool gopool.Pool

func init() {
	backgroundPool = gopool.NewPool("gopoolpi.background", math.MaxInt32, gopool.NewConfig())
	backgroundPool.SetPanicHandler(func(ctx context.Context, i interface{}) {
		SysError(fmt.Sprintf("panic in gopoolpi: %v", i))
	})
}

// Go 在后台协程池中执行函数，替代 raw go func()。
// safe for concurrent calls.
func Go(f func()) {
	backgroundPool.Go(f)
}

// CtxGo 在后台协程池中执行函数，支持 context 传递。
// safe for concurrent calls.
func CtxGo(ctx context.Context, f func()) {
	backgroundPool.CtxGo(ctx, f)
}
