package service

import (
	"context"
	"fmt"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/storage/database"
	logDB "github.com/domye/campus/storage/database/log"
	"github.com/domye/campus/types"
	"gorm.io/gorm"
)

// StatsService 监控统计业务层
type StatsService struct {
	db *gorm.DB
}

func NewStatsService() *StatsService {
	return &StatsService{db: database.GetDB()}
}

// ---------- 概览 ----------

func (s *StatsService) GetSummary(ctx context.Context) (*types.SummaryResponse, error) {
	now := time.Now()
	date := now.Format("20060102")
	resp := &types.SummaryResponse{
		Hourly: make([]int64, 24),
	}

	rdb := common.RDB
	if rdb != nil && common.RedisEnabled {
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
	var userCount, ipCount int64
	s.db.Model(&logDB.OperationLog{}).Where("created_at >= ? AND user_id != ''", todayStart).Distinct("user_id").Count(&userCount)
	s.db.Model(&logDB.OperationLog{}).Where("created_at >= ?", todayStart).Distinct("ip").Count(&ipCount)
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
// 今天优先走 Redis 计数器（实时），历史天数从 OperationLog 表聚合
func (s *StatsService) getWeeklyCounts(ctx context.Context, now time.Time) []types.DailyCount {
	result := make([]types.DailyCount, 0, 7)
	rdb := common.RDB

	for i := 6; i >= 0; i-- {
		d := now.AddDate(0, 0, -i)
		dateStr := d.Format("2006-01-02")
		dateCompact := d.Format("20060102")
		dayStart := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, d.Location())
		dayEnd := dayStart.Add(24 * time.Hour)

		var count int64

		if i == 0 && rdb != nil && common.RedisEnabled {
			// 今天：优先 Redis 实时计数
			c, err := rdb.Get(ctx, fmt.Sprintf("stats:%s:count", dateCompact)).Int64()
			if err == nil {
				count = c
			}
		}

		if count == 0 {
			// 历史天数或 Redis 不可用时：从 OperationLog 聚合
			s.db.Model(&logDB.OperationLog{}).
				Where("created_at >= ? AND created_at < ?", dayStart, dayEnd).
				Count(&count)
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
	offset := (q.Page - 1) * q.Size
	query := s.db.Model(&logDB.LoginLog{})

	if q.UserID != "" {
		query = query.Where("user_id = ?", q.UserID)
	}
	if q.Success != nil {
		query = query.Where("success = ?", *q.Success)
	}
	if q.Type > 0 {
		query = query.Where("type = ?", q.Type)
	}
	if q.StartDate != "" {
		query = query.Where("created_at >= ?", q.StartDate)
	}
	if q.EndDate != "" {
		query = query.Where("created_at <= ?", q.EndDate+" 23:59:59")
	}

	var total int64
	query.Count(&total)

	var logs []logDB.LoginLog
	query.Order("created_at desc").Offset(offset).Limit(q.Size).Find(&logs)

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
	offset := (q.Page - 1) * q.Size
	query := s.db.Model(&logDB.OperationLog{})

	if q.UserID != "" {
		query = query.Where("user_id = ?", q.UserID)
	}
	if q.Action != "" {
		query = query.Where("action = ?", q.Action)
	}
	if q.Success != nil {
		query = query.Where("success = ?", *q.Success)
	}
	if q.Type > 0 {
		query = query.Where("type = ?", q.Type)
	}
	if q.StartDate != "" {
		query = query.Where("created_at >= ?", q.StartDate)
	}
	if q.EndDate != "" {
		query = query.Where("created_at <= ?", q.EndDate+" 23:59:59")
	}

	var total int64
	query.Count(&total)

	var logs []logDB.OperationLog
	query.Order("created_at desc").Offset(offset).Limit(q.Size).Find(&logs)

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
	cutoff := time.Now().AddDate(0, 0, -30)
	s.batchDelete("login_logs", cutoff)
	s.batchDelete("operation_logs", cutoff)
}

// batchDelete 分批删除，避免大表锁
func (s *StatsService) batchDelete(table string, cutoff time.Time) {
	const limit = 1000
	for {
		res := s.db.Exec(fmt.Sprintf(
			"DELETE FROM %s WHERE created_at < ? AND ctid IN (SELECT ctid FROM %s WHERE created_at < ? LIMIT %d)",
			table, table, limit,
		), cutoff, cutoff)
		if res.Error != nil {
			common.SysError(fmt.Sprintf("清理%s失败: %v", table, res.Error))
			return
		}
		if res.RowsAffected == 0 {
			break
		}
	}
}


