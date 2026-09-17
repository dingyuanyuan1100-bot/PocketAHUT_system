package log

import (
	"github.com/domye/campus/internal/shared/oplog"
	"github.com/domye/campus/pkg/logger"
)

// 实现 pkg/logger.PersistSink。
// 依赖方向：storage → pkg/logger（合法）；gorm model 与 pkg 条目在此转换。

// failReasonMaxLen 数据库 fail_reason 列的 varchar 长度上限。
const failReasonMaxLen = 128

// truncateFailReason 截断 fail_reason 到数据库列长度上限。
func truncateFailReason(s *string) *string {
	if s == nil {
		return nil
	}
	if len(*s) <= failReasonMaxLen {
		return s
	}
	truncated := (*s)[:failReasonMaxLen]
	return &truncated
}

// BatchCreateOperationLogs 批量写入操作日志（pkg/logger 条目 → gorm model）。
func (r *LogRepo) BatchCreateOperationLogs(entries []logger.OperationLogEntry) error {
	if len(entries) == 0 {
		return nil
	}
	models := make([]OperationLog, 0, len(entries))
	for _, e := range entries {
		models = append(models, OperationLog{
			UserID:       e.UserID,
			Username:     e.Username,
			IP:           e.IP,
			Type:         e.Type,
			Action:       e.Action,
			Detail:       e.Detail,
			Success:      e.Success,
			ErrorMessage: e.ErrorMessage,
			Duration:     e.Duration,
			CreatedAt:    e.CreatedAt,
		})
	}
	return r.db.CreateInBatches(models, 500).Error
}

// BatchCreateLoginLogs 批量写入登录日志（pkg/logger 条目 → gorm model）。
func (r *LogRepo) BatchCreateLoginLogs(entries []logger.LoginLogEntry) error {
	if len(entries) == 0 {
		return nil
	}
	models := make([]LoginLog, 0, len(entries))
	for _, e := range entries {
		models = append(models, LoginLog{
			UserID:     e.UserID,
			Username:   e.Username,
			IP:         e.IP,
			UserAgent:  e.UserAgent,
			Type:       oplog.LoginType(e.Type),
			Success:    e.Success,
			FailReason: truncateFailReason(e.FailReason),
			CreatedAt:  e.CreatedAt,
		})
	}
	return r.db.CreateInBatches(models, 500).Error
}
