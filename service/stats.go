package service

import (
	"context"
	"fmt"
	"time"

	"github.com/domye/campus/common"
	storageRedis "github.com/domye/campus/storage/redis"
	logDB "github.com/domye/campus/storage/database/log"
	"github.com/domye/campus/types"
)

// StatsService 监控统计业务层
type StatsService struct{}

func NewStatsService() *StatsService {
	return &StatsService{}
}

// ---------- 概览 ----------

func (s *StatsService) GetSummary(ctx context.Context) (*types.SummaryResponse, error) {
	now := time.Now()
	date := now.Format("20060102")
	resp := &types.SummaryResponse{
		Hourly: make([]int64, 24),
	}

	rdb := storageRedis.RDB
	if rdb != nil && storageRedis.RedisEnabled {
		count, _ := rdb.Get(ctx, fmt.Sprintf("stats:%s:count", date)).Int64()
		resp.TodayRequests = count

		for i := 0; i < 24; i++ {
			h, _ := rdb.Get(ctx, fmt.Sprintf("stats:%s:pv:hour:%02d", date, i)).Int64()
			resp.Hourly[i] = h
		}

		paths, _ := rdb.ZRevRangeWithScores(ctx, "stats:top:path", 0, 9).Result()
		for _, z := range paths {
			resp.TopPaths = append(resp.TopPaths, types.PathCount{
				Path:  z.Member.(string),
				Count: int64(z.Score),
			})
		}
	}

	// 从 OperationLog 获取今日活跃用户数和 IP 数
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	userCount, _ := logDB.Default.CountDistinctUserIDs(ctx, todayStart)
	ipCount, _ := logDB.Default.CountDistinctIPs(ctx, todayStart)
	resp.TodayUsers = userCount
	resp.TodayIPs = ipCount

	// ---- 周趋势：近 7 天每日请求数 ----
	resp.WeeklyRequests = s.getWeeklyCounts(ctx, now)

	if resp.TopPaths == nil {
		resp.TopPaths = []types.PathCount{}
	}
	if resp.WeeklyRequests == nil {
		resp.WeeklyRequests = []types.DailyCount{}
	}
	return resp, nil
}

// getWeeklyCounts 查询近 7 天（含今天）的每日请求数
func (s *StatsService) getWeeklyCounts(ctx context.Context, now time.Time) []types.DailyCount {
	result := make([]types.DailyCount, 0, 7)
	rdb := storageRedis.RDB

	for i := 6; i >= 0; i-- {
		d := now.AddDate(0, 0, -i)
		dateStr := d.Format("2006-01-02")
		dateCompact := d.Format("20060102")
		dayStart := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, d.Location())
		dayEnd := dayStart.Add(24 * time.Hour)

		var count int64

		if i == 0 && rdb != nil && storageRedis.RedisEnabled {
			c, err := rdb.Get(ctx, fmt.Sprintf("stats:%s:count", dateCompact)).Int64()
			if err == nil {
				count = c
			}
		}

		if count == 0 {
			c, err := logDB.Default.CountOperationLogsByRange(ctx, dayStart, dayEnd)
			if err == nil {
				count = c
			}
		}

		result = append(result, types.DailyCount{
			Date:  dateStr,
			Count: count,
		})
	}
	return result
}

// ---------- 登录日志 ----------

func (s *StatsService) GetLoginLogs(ctx context.Context, q *types.LoginLogQuery) (*types.PaginatedRows, error) {
	filter := logDB.LoginLogFilter{
		UserID:    q.UserID,
		Success:   q.Success,
		LoginType: q.Type,
		StartDate: q.StartDate,
		EndDate:   q.EndDate,
	}

	total, logs, err := logDB.Default.ListLoginLogs(ctx, filter, q.Page, q.Size)
	if err != nil {
		return nil, err
	}

	rows := make([]types.LoginLogRow, 0, len(logs))
	for _, l := range logs {
		rows = append(rows, types.LoginLogRow{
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
		rows = []types.LoginLogRow{}
	}
	return &types.PaginatedRows{Total: total, Rows: rows}, nil
}

// ---------- 操作日志 ----------

func (s *StatsService) GetOperationLogs(ctx context.Context, q *types.OperationLogQuery) (*types.PaginatedRows, error) {
	filter := logDB.OperationLogFilter{
		UserID:    q.UserID,
		Action:    q.Action,
		Success:   q.Success,
		OpType:    q.Type,
		StartDate: q.StartDate,
		EndDate:   q.EndDate,
	}

	total, logs, err := logDB.Default.ListOperationLogs(ctx, filter, q.Page, q.Size)
	if err != nil {
		return nil, err
	}

	rows := make([]types.OperationLogRow, 0, len(logs))
	for _, l := range logs {
		rows = append(rows, types.OperationLogRow{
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
		rows = []types.OperationLogRow{}
	}
	return &types.PaginatedRows{Total: total, Rows: rows}, nil
}

// ---------- 数据清理 ----------

func (s *StatsService) StartCleanup(shutdown <-chan struct{}) {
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

func (s *StatsService) doCleanup() {
	ctx := context.Background()
	cutoff := time.Now().AddDate(0, 0, -30)
	_ = logDB.Default.BatchDeleteTable(ctx, "login_logs", cutoff)
	_ = logDB.Default.BatchDeleteTable(ctx, "operation_logs", cutoff)
}
