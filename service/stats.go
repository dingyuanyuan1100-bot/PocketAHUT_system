package service

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/model"
	"github.com/domye/campus/types"
	"gorm.io/gorm"
)

// StatsService 监控统计业务层
type StatsService struct {
	db *gorm.DB
}

func NewStatsService() *StatsService {
	return &StatsService{db: model.GetDB()}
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

		ips, _ := rdb.ZRevRangeWithScores(ctx, "stats:top:ip", 0, 9).Result()
		for _, z := range ips {
			resp.TopIPs = append(resp.TopIPs, types.IPCount{
				IP:    z.Member.(string),
				Count: int64(z.Score),
			})
		}
	}

	// 从 OperationLog 获取今日活跃用户数和 IP 数
	todayStart := now.Truncate(24 * time.Hour)
	var userCount, ipCount int64
	s.db.Model(&model.OperationLog{}).Where("created_at >= ? AND user_id != ''", todayStart).Distinct("user_id").Count(&userCount)
	s.db.Model(&model.OperationLog{}).Where("created_at >= ?", todayStart).Distinct("ip").Count(&ipCount)
	resp.TodayUsers = userCount
	resp.TodayIPs = ipCount

	// ---- 周趋势：近 7 天每日请求数 ----
	resp.WeeklyRequests = s.getWeeklyCounts(ctx, now)

	if resp.TopPaths == nil {
		resp.TopPaths = []types.PathCount{}
	}
	if resp.TopIPs == nil {
		resp.TopIPs = []types.IPCount{}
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
			s.db.Model(&model.OperationLog{}).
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

// ---------- 用户请求统计 ----------

func (s *StatsService) GetUsers(ctx context.Context, page, size int) (*types.PaginatedResponse, error) {
	todayStart := time.Now().Truncate(24 * time.Hour)
	offset := (page - 1) * size

	type userRow struct {
		UserID   string
		Username string
		Cnt      int64
	}
	var rows []userRow
	s.db.Model(&model.OperationLog{}).
		Select("user_id, username, count(*) as cnt").
		Where("created_at >= ? AND user_id != ''", todayStart).
		Group("user_id, username").
		Order("cnt desc").
		Offset(offset).Limit(size).Scan(&rows)

	var total int64
	s.db.Model(&model.OperationLog{}).
		Where("created_at >= ? AND user_id != ''", todayStart).
		Distinct("user_id").Count(&total)

	result := make([]types.UserStatsRow, 0, len(rows))
	for _, r := range rows {
		var actions []string
		s.db.Model(&model.OperationLog{}).
			Select("distinct action").
			Where("user_id = ? AND created_at >= ?", r.UserID, todayStart).
			Pluck("action", &actions)

		var lastReq time.Time
		s.db.Model(&model.OperationLog{}).
			Select("max(created_at)").
			Where("user_id = ?", r.UserID).
			Scan(&lastReq)

		result = append(result, types.UserStatsRow{
			UserID:       r.UserID,
			Username:     r.Username,
			RequestCount: r.Cnt,
			Paths:        actions,
			LastRequest:  lastReq.Format(time.RFC3339),
		})
	}

	if result == nil {
		result = []types.UserStatsRow{}
	}
	return &types.PaginatedResponse{Total: total, Rows: result}, nil
}

// ---------- IP 请求统计 ----------

func (s *StatsService) GetIPs(ctx context.Context, page, size int) (*types.PaginatedResponse, error) {
	todayStart := time.Now().Truncate(24 * time.Hour)
	offset := (page - 1) * size

	type ipRow struct {
		IP  string
		Cnt int64
	}
	var rows []ipRow
	s.db.Model(&model.OperationLog{}).
		Select("ip, count(*) as cnt").
		Where("created_at >= ?", todayStart).
		Group("ip").
		Order("cnt desc").
		Offset(offset).Limit(size).Scan(&rows)

	var total int64
	s.db.Model(&model.OperationLog{}).
		Where("created_at >= ?", todayStart).
		Distinct("ip").Count(&total)

	result := make([]types.IPStatsRow, 0, len(rows))
	for _, r := range rows {
		var actions []string
		s.db.Model(&model.OperationLog{}).
			Select("distinct action").
			Where("ip = ? AND created_at >= ?", r.IP, todayStart).
			Pluck("action", &actions)

		var userIDs []string
		s.db.Model(&model.OperationLog{}).
			Select("distinct user_id").
			Where("ip = ? AND created_at >= ? AND user_id != ''", r.IP, todayStart).
			Pluck("user_id", &userIDs)

		var lastReq time.Time
		s.db.Model(&model.OperationLog{}).
			Select("max(created_at)").
			Where("ip = ?", r.IP).
			Scan(&lastReq)

		result = append(result, types.IPStatsRow{
			IP:           r.IP,
			RequestCount: r.Cnt,
			Paths:        actions,
			UserIDs:      userIDs,
			LastRequest:  lastReq.Format(time.RFC3339),
		})
	}

	if result == nil {
		result = []types.IPStatsRow{}
	}
	return &types.PaginatedResponse{Total: total, Rows: result}, nil
}

// ---------- 高频 IP 检测 ----------

func (s *StatsService) GetHotIPs(ctx context.Context) ([]types.HotIPRow, error) {
	rdb := common.RDB
	if rdb == nil || !common.RedisEnabled {
		return []types.HotIPRow{}, nil
	}

	date := time.Now().Format("20060102")

	totalStr, _ := rdb.Get(ctx, fmt.Sprintf("stats:%s:count", date)).Result()
	totalRequests := parseInt(totalStr)
	if totalRequests == 0 {
		totalRequests = 1
	}

	ips, _ := rdb.ZRevRangeWithScores(ctx, "stats:top:ip", 0, 19).Result()

	avgPerIP := float64(totalRequests) / float64(len(ips)+1)
	threshold := int64(math.Ceil(avgPerIP * 3))

	result := make([]types.HotIPRow, 0)
	for _, z := range ips {
		ip := z.Member.(string)
		// 排除环回地址（本地开发/测试流量，非真实用户）
		if ip == "::1" || ip == "127.0.0.1" || ip == "localhost" {
			continue
		}
		count := int64(z.Score)
		if count > threshold {
			risk := "low"
			if count > threshold*3 {
				risk = "high"
			} else if count > threshold*2 {
				risk = "medium"
			}
			result = append(result, types.HotIPRow{
				IP:        ip,
				Requests:  count,
				Threshold: threshold,
				Risk:      risk,
			})
		}
	}
	if result == nil {
		result = []types.HotIPRow{}
	}
	return result, nil
}

// ---------- 登录日志 ----------

func (s *StatsService) GetLoginLogs(ctx context.Context, q *types.LoginLogQuery) (*types.PaginatedResponse, error) {
	offset := (q.Page - 1) * q.Size
	query := s.db.Model(&model.LoginLog{})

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

	var logs []model.LoginLog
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
	return &types.PaginatedResponse{Total: total, Rows: rows}, nil
}

// ---------- 操作日志 ----------

func (s *StatsService) GetOperationLogs(ctx context.Context, q *types.OperationLogQuery) (*types.PaginatedResponse, error) {
	offset := (q.Page - 1) * q.Size
	query := s.db.Model(&model.OperationLog{})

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

	var logs []model.OperationLog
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
	return &types.PaginatedResponse{Total: total, Rows: rows}, nil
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

// ---------- 辅助方法 ----------

func parseInt(s string) int64 {
	var n int64
	for _, c := range s {
		if c >= '0' && c <= '9' {
			n = n*10 + int64(c-'0')
		} else {
			break
		}
	}
	return n
}
