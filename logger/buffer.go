package logger

import (
	"fmt"
	"sync"
	"time"

	"github.com/domye/campus/common"
	logDB "github.com/domye/campus/storage/database/log"
)

// 统一的日志缓冲通道，供中间件和业务代码使用
var ch = make(chan any, 2048)

// closeCh 关闭信号，用于优雅停止后台工作协程
var closeCh = make(chan struct{})

// wg 等待后台工作协程完成
var wg sync.WaitGroup

func init() {
	wg.Add(1)
	common.Go(worker)
}

// Stop 优雅关闭日志缓冲协程：等待未处理日志刷入数据库后退出。
func Stop() {
	close(closeCh)
	wg.Wait()
}

// Push 推入日志条目（非阻塞，满则丢弃）
func Push(v any) {
	select {
	case ch <- v:
	default:
	}
}

func worker() {
	defer wg.Done()

	const (
		batchSize     = 100
		flushInterval = 500 * time.Millisecond
	)
	opBuf := make([]logDB.OperationLog, 0, batchSize)
	loginBuf := make([]logDB.LoginLog, 0, batchSize)
	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	flush := func() {
		if len(opBuf) > 0 {
			if err := logDB.BatchCreateOperationLogs(opBuf); err != nil {
				common.SysError(fmt.Sprintf("批量写入操作日志失败(%d条): %v", len(opBuf), err))
			}
			opBuf = opBuf[:0]
		}
		if len(loginBuf) > 0 {
			if err := logDB.BatchCreateLoginLogs(loginBuf); err != nil {
				common.SysError(fmt.Sprintf("批量写入登录日志失败(%d条): %v", len(loginBuf), err))
			}
			loginBuf = loginBuf[:0]
		}
	}

	for {
		select {
		case <-closeCh:
			// 收到关闭信号，刷完缓冲区后退出
			flush()
			return
		case entry := <-ch:
			switch v := entry.(type) {
			case logDB.OperationLog:
				opBuf = append(opBuf, v)
				if len(opBuf) >= batchSize {
					flush()
				}
			case logDB.LoginLog:
				loginBuf = append(loginBuf, v)
				if len(loginBuf) >= batchSize {
					flush()
				}
			}
		case <-ticker.C:
			flush()
		}
	}
}
