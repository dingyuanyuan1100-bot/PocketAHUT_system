package log

import (
	"context"
	"time"
)

// LogRepoInterface 日志仓库接口，供 stats 等服务层依赖。
type LogRepoInterface interface {
	CountDistinctUserIDs(ctx context.Context, since time.Time) (int64, error)
	CountDistinctIPs(ctx context.Context, since time.Time) (int64, error)
	CountOperationLogsByRange(ctx context.Context, start, end time.Time) (int64, error)
	ListLoginLogs(ctx context.Context, filter LoginLogFilter, page, size int) (total int64, logs []LoginLog, err error)
	ListOperationLogs(ctx context.Context, filter OperationLogFilter, page, size int) (total int64, logs []OperationLog, err error)
	BatchDeleteTable(ctx context.Context, table string, cutoff time.Time) error
	BatchDeleteByType(ctx context.Context, table string, logType int, cutoff time.Time) error
}
