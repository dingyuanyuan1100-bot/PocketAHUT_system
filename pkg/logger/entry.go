package logger

import "time"

// OperationLogEntry 操作日志条目（纯数据传输，无 gorm 依赖）。
type OperationLogEntry struct {
	UserID       string
	Username     string
	IP           string
	Type         int
	Action       string
	Detail       string
	Success      int
	ErrorMessage *string
	Duration     int64
	CreatedAt    time.Time
}

// LoginLogEntry 登录日志条目（纯数据传输，无 gorm 依赖）。
type LoginLogEntry struct {
	UserID     string
	Username   string
	IP         string
	UserAgent  string
	Type       int
	Success    int
	FailReason *string
	CreatedAt  time.Time
}
