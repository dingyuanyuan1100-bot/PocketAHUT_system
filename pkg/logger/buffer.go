package logger

import (
	"fmt"
	"sync"
	"time"

	"github.com/domye/campus/pkg/gopool"
)

// Logger 日志缓冲器，封装批量写入与优雅关闭逻辑。
// 通过 DI 注入 sink：单实例（defaultLogger）承载全局 Push 与注入路径。
type Logger struct {
	logRepo  PersistSink
	ch       chan any
	closeCh  chan struct{}
	stopOnce sync.Once
	wg       sync.WaitGroup
}

// defaultLogger 是包级唯一实例，同时服务全局 Push/Stop 与注入路径。
var defaultLogger = &Logger{
	ch:      make(chan any, 2048),
	closeCh: make(chan struct{}),
}

func init() {
	defaultLogger.wg.Add(1)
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
		logRepo: sink,
		ch:      make(chan any, 2048),
		closeCh: make(chan struct{}),
	}
	l.wg.Add(1)
	gopool.Go(l.worker)
	return l
}

// SetLogRepo 设置全局日志实例的持久化仓库（由初始化流程注入）。
func SetLogRepo(r PersistSink) {
	defaultLogger.logRepo = r
}

// Stop 优雅关闭默认 Logger 的后台工作协程。
func Stop() {
	defaultLogger.Stop()
}

// Stop 优雅关闭 Logger 的后台工作协程：等待未处理日志刷入数据库后退出。
func (l *Logger) Stop() {
	l.stopOnce.Do(func() {
		close(l.closeCh)
	})
	l.wg.Wait()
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
	defer l.wg.Done()

	const (
		batchSize     = 100
		flushInterval = 500 * time.Millisecond
	)
	opBuf := make([]OperationLogEntry, 0, batchSize)
	loginBuf := make([]LoginLogEntry, 0, batchSize)
	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	flush := func() {
		if l.logRepo == nil {
			return
		}
		if len(opBuf) > 0 {
			if err := l.logRepo.BatchCreateOperationLogs(opBuf); err != nil {
				fmt.Printf("[SYS] 批量写入操作日志失败(%d条): %v\n", len(opBuf), err)
			}
			opBuf = opBuf[:0]
		}
		if len(loginBuf) > 0 {
			if err := l.logRepo.BatchCreateLoginLogs(loginBuf); err != nil {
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
