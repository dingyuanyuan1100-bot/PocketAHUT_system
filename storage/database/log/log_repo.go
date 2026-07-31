package log

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type LogRepo struct {
	db *gorm.DB
}

func NewLogRepo(db *gorm.DB) *LogRepo {
	return &LogRepo{db}
}

func (r *LogRepo) CreateLoginLog(log *LoginLog) error {
	return r.db.Create(log).Error
}

func (r *LogRepo) BatchCreateLoginLogModels(logs []LoginLog) error {
	if len(logs) == 0 {
		return nil
	}
	return r.db.CreateInBatches(logs, 500).Error
}

func (r *LogRepo) CreateOperationLog(log *OperationLog) error {
	return r.db.Create(log).Error
}

func (r *LogRepo) BatchCreateOperationLogModels(logs []OperationLog) error {
	if len(logs) == 0 {
		return nil
	}
	return r.db.CreateInBatches(logs, 500).Error
}

// ---------- 统计查询 ----------

// CountDistinctUserIDs 统计某时间后的不同用户数
func (r *LogRepo) CountDistinctUserIDs(ctx context.Context, since time.Time) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&OperationLog{}).
		Where("created_at >= ? AND user_id != ''", since).
		Distinct("user_id").
		Count(&count).Error
	return count, err
}

// CountDistinctIPs 统计某时间后的不同 IP 数
func (r *LogRepo) CountDistinctIPs(ctx context.Context, since time.Time) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&OperationLog{}).
		Where("created_at >= ?", since).
		Distinct("ip").
		Count(&count).Error
	return count, err
}

// CountOperationLogsByRange 统计指定时间范围内的操作日志数
func (r *LogRepo) CountOperationLogsByRange(ctx context.Context, start, end time.Time) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&OperationLog{}).
		Where("created_at >= ? AND created_at < ?", start, end).
		Count(&count).Error
	return count, err
}

// ---------- 登录日志查询 ----------

type LoginLogFilter struct {
	UserID    string
	Success   *int
	LoginType int
	StartDate string
	EndDate   string
}

func (r *LogRepo) ListLoginLogs(ctx context.Context, loginLogFilter LoginLogFilter, page, size int) (total int64, logs []LoginLog, err error) {
	query := r.db.WithContext(ctx).Model(&LoginLog{})
	if loginLogFilter.UserID != "" {
		query = query.Where("user_id = ?", loginLogFilter.UserID)
	}
	if loginLogFilter.Success != nil {
		query = query.Where("success = ?", *loginLogFilter.Success)
	}
	if loginLogFilter.LoginType > 0 {
		query = query.Where("type = ?", loginLogFilter.LoginType)
	}
	if loginLogFilter.StartDate != "" {
		query = query.Where("created_at >= ?", loginLogFilter.StartDate)
	}
	if loginLogFilter.EndDate != "" {
		query = query.Where("created_at <= ?", loginLogFilter.EndDate+" 23:59:59")
	}

	if err := query.Count(&total).Error; err != nil {
		return 0, nil, err
	}
	err = query.Order("created_at desc").Offset((page - 1) * size).Limit(size).Find(&logs).Error
	return
}

// ---------- 操作日志查询 ----------

type OperationLogFilter struct {
	UserID    string
	Action    string
	Success   *int
	OpType    int
	StartDate string
	EndDate   string
}

func (r *LogRepo) ListOperationLogs(ctx context.Context, operationLogFilter OperationLogFilter, page, size int) (total int64, logs []OperationLog, err error) {
	query := r.db.WithContext(ctx).Model(&OperationLog{})
	if operationLogFilter.UserID != "" {
		query = query.Where("user_id = ?", operationLogFilter.UserID)
	}
	if operationLogFilter.Action != "" {
		query = query.Where("action = ?", operationLogFilter.Action)
	}
	if operationLogFilter.Success != nil {
		query = query.Where("success = ?", *operationLogFilter.Success)
	}
	if operationLogFilter.OpType > 0 {
		query = query.Where("type = ?", operationLogFilter.OpType)
	}
	if operationLogFilter.StartDate != "" {
		query = query.Where("created_at >= ?", operationLogFilter.StartDate)
	}
	if operationLogFilter.EndDate != "" {
		query = query.Where("created_at <= ?", operationLogFilter.EndDate+" 23:59:59")
	}

	if err := query.Count(&total).Error; err != nil {
		return 0, nil, err
	}
	err = query.Order("created_at desc").Offset((page - 1) * size).Limit(size).Find(&logs).Error
	return
}

// ---------- 清理 ----------

// checkLogTable 校验日志表名白名单，防止动态表名被外部输入注入
func checkLogTable(table string) error {
	switch table {
	case "login_logs", "operation_logs":
		return nil
	default:
		return fmt.Errorf("非法的日志表名: %s", table)
	}
}

// BatchDeleteTable 分批删除过期数据，避免大表锁
// 基于主键 id 分批删除，保证子查询结果确定且稳定
func (r *LogRepo) BatchDeleteTable(ctx context.Context, table string, cutoff time.Time) error {
	if err := checkLogTable(table); err != nil {
		return err
	}
	const limit = 1000
	for {
		res := r.db.WithContext(ctx).Exec(fmt.Sprintf(
			"DELETE FROM %s WHERE id IN (SELECT id FROM %s WHERE created_at < ? ORDER BY id LIMIT %d)",
			table, table, limit,
		), cutoff)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return nil
		}
	}
}

// BatchDeleteByType 分批删除指定类型的过期数据，避免大表锁
func (r *LogRepo) BatchDeleteByType(ctx context.Context, table string, logType int, cutoff time.Time) error {
	if err := checkLogTable(table); err != nil {
		return err
	}
	const limit = 1000
	for {
		res := r.db.WithContext(ctx).Exec(fmt.Sprintf(
			"DELETE FROM %s WHERE type = ? AND id IN (SELECT id FROM %s WHERE type = ? AND created_at < ? ORDER BY id LIMIT %d)",
			table, table, limit,
		), logType, logType, cutoff)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return nil
		}
	}
}
