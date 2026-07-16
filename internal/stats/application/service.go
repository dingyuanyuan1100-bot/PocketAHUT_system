package application

import (
	"context"
	"time"

	"github.com/domye/campus/common"
	logDB "github.com/domye/campus/storage/database/log"
	"github.com/domye/campus/storage/redis/stats"
	"github.com/domye/campus/pkg/apperror"
)

// Service 监控统计业务层
type Service struct {
	logRepo   logDB.LogRepoInterface
	statsRepo stats.StatsRepoInterface
}

// NewService 创建监控统计服务
func NewService(logRepo logDB.LogRepoInterface, statsRepo stats.StatsRepoInterface) *Service {
	return &Service{logRepo: logRepo, statsRepo: statsRepo}
}

// GetSummary 获取监控概览
func (s *Service) GetSummary(ctx context.Context) (*SummaryResponse, error) {
	now := time.Now()
	resp := &SummaryResponse{
		Hourly: make([]int64, 24),
	}

	resp.TodayRequests = s.statsRepo.GetTodayCount(ctx, now)
	copy(resp.Hourly, s.statsRepo.GetHourlyCounts(ctx, now))
	for _, p := range s.statsRepo.GetTopPaths(ctx, 10) {
		resp.TopPaths = append(resp.TopPaths, PathCount{
			Path:  p.Path,
			Count: p.Count,
		})
	}

	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	userCount, _ := s.logRepo.CountDistinctUserIDs(ctx, todayStart)
	ipCount, _ := s.logRepo.CountDistinctIPs(ctx, todayStart)
	resp.TodayUsers = userCount
	resp.TodayIPs = ipCount

	resp.WeeklyRequests = s.getWeeklyCounts(ctx, now)

	if resp.TopPaths == nil {
		resp.TopPaths = []PathCount{}
	}
	if resp.WeeklyRequests == nil {
		resp.WeeklyRequests = []DailyCount{}
	}
	return resp, nil
}

func (s *Service) getWeeklyCounts(ctx context.Context, now time.Time) []DailyCount {
	result := make([]DailyCount, 0, 7)
	for i := 6; i >= 0; i-- {
		d := now.AddDate(0, 0, -i)
		dateStr := d.Format("2006-01-02")
		dateCompact := d.Format("20060102")
		dayStart := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, d.Location())
		dayEnd := dayStart.Add(24 * time.Hour)

		var count int64
		if i == 0 {
			count = s.statsRepo.GetDailyCount(ctx, dateCompact)
		}
		if count == 0 {
			c, err := s.logRepo.CountOperationLogsByRange(ctx, dayStart, dayEnd)
			if err == nil {
				count = c
			}
		}
		result = append(result, DailyCount{Date: dateStr, Count: count})
	}
	return result
}

// GetLoginLogs 查询登录日志
func (s *Service) GetLoginLogs(ctx context.Context, q *LoginLogQuery) (*apperror.PaginatedRows, error) {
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

	rows := make([]LoginLogRow, 0, len(logs))
	for _, l := range logs {
		rows = append(rows, LoginLogRow{
			ID:         l.ID,
			UserID:     l.UserID,
			Username:   l.Username,
			IP:         l.IP,
			UserAgent:  l.UserAgent,
			Type:       l.Type,
			Success:    l.Success,
			FailReason: common.StringValue(l.FailReason),
			CreatedAt:  l.CreatedAt.Format(time.RFC3339),
		})
	}
	if rows == nil {
		rows = []LoginLogRow{}
	}
	return &apperror.PaginatedRows{Total: total, Rows: rows}, nil
}

// GetOperationLogs 查询操作日志
func (s *Service) GetOperationLogs(ctx context.Context, q *OperationLogQuery) (*apperror.PaginatedRows, error) {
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

	rows := make([]OperationLogRow, 0, len(logs))
	for _, l := range logs {
		rows = append(rows, OperationLogRow{
			ID:           l.ID,
			UserID:       l.UserID,
			Username:     l.Username,
			IP:           l.IP,
			Type:         l.Type,
			Action:       l.Action,
			Detail:       l.Detail,
			Success:      l.Success,
			ErrorMessage: common.StringValue(l.ErrorMessage),
			CreatedAt:    l.CreatedAt.Format(time.RFC3339),
		})
	}
	if rows == nil {
		rows = []OperationLogRow{}
	}
	return &apperror.PaginatedRows{Total: total, Rows: rows}, nil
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
			common.SysLog("日志清理协程已退出")
			return
		}
	}
}

func (s *Service) doCleanup() {
	ctx := context.Background()
	cutoff := time.Now().AddDate(0, 0, -30)
	_ = s.logRepo.BatchDeleteTable(ctx, "login_logs", cutoff)
	_ = s.logRepo.BatchDeleteTable(ctx, "operation_logs", cutoff)
}
