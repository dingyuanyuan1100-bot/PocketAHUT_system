package logger

import (
	"fmt"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/model"
)

// 统一的日志缓冲通道，供中间件和业务代码使用
var ch = make(chan any, 2048)

// Push 推入日志条目（非阻塞，满则丢弃）
func Push(v any) {
	select {
	case ch <- v:
	default:
	}
}

func init() {
	go worker()
}

func worker() {
	const (
		batchSize     = 100
		flushInterval = 500 * time.Millisecond
	)
	opBuf := make([]model.OperationLog, 0, batchSize)
	loginBuf := make([]model.LoginLog, 0, batchSize)
	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	flush := func() {
		if len(opBuf) > 0 {
			if err := model.BatchCreateOperationLogs(opBuf); err != nil {
				common.SysError(fmt.Sprintf("批量写入操作日志失败(%d条): %v", len(opBuf), err))
			}
			opBuf = opBuf[:0]
		}
		if len(loginBuf) > 0 {
			if err := model.BatchCreateLoginLogs(loginBuf); err != nil {
				common.SysError(fmt.Sprintf("批量写入登录日志失败(%d条): %v", len(loginBuf), err))
			}
			loginBuf = loginBuf[:0]
		}
	}

	for {
		select {
		case entry := <-ch:
			switch v := entry.(type) {
			case model.OperationLog:
				opBuf = append(opBuf, v)
				if len(opBuf) >= batchSize {
					flush()
				}
			case model.LoginLog:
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
