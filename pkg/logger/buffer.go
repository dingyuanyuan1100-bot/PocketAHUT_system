package logger

import (
	"fmt"
	"sync"
	"time"

	"github.com/domye/campus/pkg/gopool"
)

// Logger 日志缓冲器，封装批量写入与优雅关闭逻辑。
// 通过 DI 注入以替代包级全局变量。
type Logger struct {
	logRepo  PersistSink
	ch       chan any
	closeCh  chan struct{}
	stopOnce sync.Once
	wg       sync.WaitGroup
}

// defaultLogger 是包级默认实例，保证全局 Push/Stop/SetLogRepo 向后兼容。
var defaultLogger = &Logger{
	ch:      make(chan any, 2048),
	closeCh: make(chan struct{}),
}

func init() {
	defaultLogger.wg.Add(1)
	gopool.Go(defaultLogger.worker)
}

// NewLogger 创建并启动一个独立的 Logger 实例。
// sink 参数为日志持久化实现，可为 nil（nil 时仅缓冲丢弃，不持久化）。
func NewLogger(sink PersistSink) *Logger {
	l := &Logger{
		logRepo: sink,
		ch:      make(chan any, 2048),
		closeCh: make(chan struct{}),
	}
	l.wg.Add(1)
	gopool.Go(l.worker)
	return l
}

// SetLogRepo 设置默认日志仓库实例（由 migrate.go 在初始化时注入）。
// 向后兼容保留，新代码应通过 DI 注入 Logger。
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
