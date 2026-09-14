package logger

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/domye/campus/pkg/gopool"
)

// stopTimeout Stop 等待未处理日志落库的上界：DB 挂起时不得阻塞进程退出。
// 包级 var 便于测试缩短（生产不修改）。
var stopTimeout = 10 * time.Second

// Logger 日志缓冲器，封装批量写入与优雅关闭逻辑。
// 通过 DI 注入 sink：单实例（defaultLogger）承载全局 Push 与注入路径。
// 并发语义：Push 可从任意协程调用（非阻塞，满则丢）；sink 可运行期替换（原子指针）。
type Logger struct {
	logRepo  atomic.Pointer[PersistSink]
	ch       chan any
	closeCh  chan struct{}
	done     chan struct{}
	stopOnce sync.Once
}

// defaultLogger 是包级唯一实例，同时服务全局 Push/Stop 与注入路径。
var defaultLogger = &Logger{
	ch:      make(chan any, 2048),
	closeCh: make(chan struct{}),
	done:    make(chan struct{}),
}

func init() {
	gopool.Go(defaultLogger.worker)
}

// NewLogger 返回全局唯一日志实例并注入持久化 sink。
// sink 可为 nil（nil 时仅缓冲丢弃，不持久化）。
func NewLogger(sink PersistSink) *Logger {
	SetLogRepo(sink)
	return defaultLogger
}

// newLogger 创建独立 Logger 实例（测试用，不参与全局轨）。
func newLogger(sink PersistSink) *Logger {
	l := &Logger{
		ch:      make(chan any, 2048),
		closeCh: make(chan struct{}),
		done:    make(chan struct{}),
	}
	l.setSink(sink)
	gopool.Go(l.worker)
	return l
}

// SetLogRepo 设置全局日志实例的持久化仓库（由初始化流程注入）。
func SetLogRepo(r PersistSink) {
	defaultLogger.setSink(r)
}

// setSink 原子替换持久化 sink。worker 协程在运行期并发读取该字段，
// 故不能裸写（此前 SetLogRepo 与 worker 的读取构成数据竞争）。
func (l *Logger) setSink(sink PersistSink) {
	if sink == nil {
		l.logRepo.Store(nil)
		return
	}
	l.logRepo.Store(&sink)
}

// sink 返回当前持久化 sink；未注入时为 nil。
func (l *Logger) sink() PersistSink {
	if p := l.logRepo.Load(); p != nil {
		return *p
	}
	return nil
}

// Stop 优雅关闭默认 Logger 的后台工作协程。
func Stop() {
	defaultLogger.Stop()
}

// Stop 优雅关闭 Logger 的后台工作协程：等待未处理日志刷入数据库后退出；
// 超过 stopTimeout 则放弃等待（避免 DB 挂起导致进程关不掉，worker 随进程退出）。
func (l *Logger) Stop() {
	l.stopOnce.Do(func() {
		close(l.closeCh)
	})
	select {
	case <-l.done:
	case <-time.After(stopTimeout):
		fmt.Printf("[SYS] 日志落库超时(%s)，仍有未落库日志\n", stopTimeout)
	}
}

// Push 推入日志条目到默认 Logger（非阻塞，满则丢弃）。
func Push(v any) {
	defaultLogger.Push(v)
}

// Push 推入日志条目（非阻塞，满则丢弃）。
func (l *Logger) Push(v any) {
	select {
	case l.ch <- v:
	default:
	}
}

//nolint:gocognit,cyclop,funlen // 日志批处理主循环：状态（缓冲、计时、锁）在迭代间共享，拆成子函数只会把状态改成显式参数传递，可读性反而下降。
func (l *Logger) worker() {
	defer close(l.done)

	const (
		batchSize     = 100
		flushInterval = 500 * time.Millisecond
	)
	opBuf := make([]OperationLogEntry, 0, batchSize)
	loginBuf := make([]LoginLogEntry, 0, batchSize)
	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	flush := func() {
		repo := l.sink()
		if repo == nil {
			return
		}
		if len(opBuf) > 0 {
			if err := repo.BatchCreateOperationLogs(opBuf); err != nil {
				fmt.Printf("[SYS] 批量写入操作日志失败(%d条): %v\n", len(opBuf), err)
			}
			opBuf = opBuf[:0]
		}
		if len(loginBuf) > 0 {
			if err := repo.BatchCreateLoginLogs(loginBuf); err != nil {
				fmt.Printf("[SYS] 批量写入登录日志失败(%d条): %v\n", len(loginBuf), err)
			}
			loginBuf = loginBuf[:0]
		}
	}

	// appendEntry 按类型追加到对应缓冲区，达到批量阈值即 flush。
	appendEntry := func(v any) {
		switch item := v.(type) {
		case OperationLogEntry:
			opBuf = append(opBuf, item)
			if len(opBuf) >= batchSize {
				flush()
			}
		case LoginLogEntry:
			loginBuf = append(loginBuf, item)
			if len(loginBuf) >= batchSize {
				flush()
			}
		}
	}

	for {
		select {
		case <-l.closeCh:
			// 收到关闭信号：先 drain ch 中剩余条目再 flush，
			// 避免 select 随机性在 ch 仍有数据时直接退出导致丢失。
		drain:
			for {
				select {
				case entry := <-l.ch:
					appendEntry(entry)
				default:
					break drain
				}
			}
			flush()
			return
		case entry := <-l.ch:
			appendEntry(entry)
		case <-ticker.C:
			flush()
		}
	}
}
