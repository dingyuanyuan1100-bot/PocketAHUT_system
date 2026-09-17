package application

import (
	"context"
	"time"

	"github.com/domye/campus/internal/shared/oplog"
	"github.com/domye/campus/internal/status/domain"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/pkg/strutil"
	logDB "github.com/domye/campus/storage/database/log"
)

// Service 监控统计业务层
type Service struct {
	logRepo logDB.LogRepoInterface
}

// NewService 创建监控统计服务
func NewService(logRepo logDB.LogRepoInterface) *Service {
	return &Service{logRepo: logRepo}
}

// GetLoginLogs 查询登录日志
func (s *Service) GetLoginLogs(ctx context.Context, q *domain.LoginLogQuery) (*httputil.PaginatedRows, error) {
	filter := logDB.LoginLogFilter{
		UserID:    q.UserID,
		Success:   q.Success,
		LoginType: q.Type,
		StartDate: q.StartDate,
		EndDate:   q.EndDate,
	}

	total, logs, err := s.logRepo.ListLoginLogs(ctx, filter, q.Page, q.Size)
	if err != nil {
		return nil, err
	}

	rows := make([]domain.LoginLogRow, 0, len(logs))
	for _, l := range logs {
		rows = append(rows, domain.LoginLogRow{
			ID:         l.ID,
			UserID:     l.UserID,
			Username:   l.Username,
			IP:         l.IP,
			UserAgent:  l.UserAgent,
			Type:       int(l.Type),
			Success:    l.Success,
			FailReason: strutil.StringValue(l.FailReason),
			CreatedAt:  l.CreatedAt.Format(time.RFC3339),
		})
	}
	if rows == nil {
		rows = []domain.LoginLogRow{}
	}
	return &httputil.PaginatedRows{Total: total, Rows: rows}, nil
}

// GetOperationLogs 查询操作日志
func (s *Service) GetOperationLogs(ctx context.Context, q *domain.OperationLogQuery) (*httputil.PaginatedRows, error) {
	filter := logDB.OperationLogFilter{
		UserID:    q.UserID,
		Action:    q.Action,
		Success:   q.Success,
		OpType:    q.Type,
		StartDate: q.StartDate,
		EndDate:   q.EndDate,
	}

	total, logs, err := s.logRepo.ListOperationLogs(ctx, filter, q.Page, q.Size)
	if err != nil {
		return nil, err
	}

	rows := make([]domain.OperationLogRow, 0, len(logs))
	for _, l := range logs {
		rows = append(rows, domain.OperationLogRow{
			ID:           l.ID,
			UserID:       l.UserID,
			Username:     l.Username,
			IP:           l.IP,
			Type:         l.Type,
			Action:       l.Action,
			Detail:       l.Detail,
			Success:      l.Success,
			ErrorMessage: strutil.StringValue(l.ErrorMessage),
			CreatedAt:    l.CreatedAt.Format(time.RFC3339),
		})
	}
	if rows == nil {
		rows = []domain.OperationLogRow{}
	}
	return &httputil.PaginatedRows{Total: total, Rows: rows}, nil
}

// StartCleanup 启动日志清理协程（保留 30 天）
func (s *Service) StartCleanup(shutdown <-chan struct{}) {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	s.doCleanup()

	for {
		select {
		case <-ticker.C:
			s.doCleanup()
		case <-shutdown:
			logger.SysLog("日志清理协程已退出")
			return
		}
	}
}

// logCleanupTimeout 单轮日志清理的总上界（三条 DELETE 串行，含分批循环）。
const logCleanupTimeout = 10 * time.Minute

func (s *Service) doCleanup() {
	ctx, cancel := context.WithTimeout(context.Background(), logCleanupTimeout)
	defer cancel()
	cutoff := time.Now().AddDate(0, 0, -30)
	if err := s.logRepo.BatchDeleteTable(ctx, "login_logs", cutoff); err != nil {
		logger.SysError("清理登录日志失败: " + err.Error())
	}
	if err := s.logRepo.BatchDeleteTable(ctx, "operation_logs", cutoff); err != nil {
		logger.SysError("清理操作日志失败: " + err.Error())
	}

	// 监控错误保留 7 天
	monitorCutoff := time.Now().AddDate(0, 0, -7)
	if err := s.logRepo.BatchDeleteByType(ctx, "operation_logs", oplog.LogTypeMonitorError, monitorCutoff); err != nil {
		logger.SysError("清理监控错误日志失败: " + err.Error())
	}
}
