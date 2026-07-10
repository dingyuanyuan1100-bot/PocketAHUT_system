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

var Default LogRepo

func SetDB(db *gorm.DB) {
	Default = *newLogRepo(db)
}

func newLogRepo(db *gorm.DB) *LogRepo {
	return &LogRepo{db}
}

func (r *LogRepo) CreateLoginLog(log *LoginLog) error {
	return r.db.Create(log).Error
}

func (r *LogRepo) BatchCreateLoginLogs(logs []LoginLog) error {
	if len(logs) == 0 {
		return nil
	}
	return r.db.CreateInBatches(logs, 500).Error
}

func (r *LogRepo) CreateOperationLog(log *OperationLog) error {
	return r.db.Create(log).Error
}

func (r *LogRepo) BatchCreateOperationLogs(logs []OperationLog) error {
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

func (r *LogRepo) ListLoginLogs(ctx context.Context, f LoginLogFilter, page, size int) (total int64, logs []LoginLog, err error) {
	query := r.db.WithContext(ctx).Model(&LoginLog{})
	if f.UserID != "" {
		query = query.Where("user_id = ?", f.UserID)
	}
	if f.Success != nil {
		query = query.Where("success = ?", *f.Success)
	}
	if f.LoginType > 0 {
		query = query.Where("type = ?", f.LoginType)
	}
	if f.StartDate != "" {
		query = query.Where("created_at >= ?", f.StartDate)
	}
	if f.EndDate != "" {
		query = query.Where("created_at <= ?", f.EndDate+" 23:59:59")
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

func (r *LogRepo) ListOperationLogs(ctx context.Context, f OperationLogFilter, page, size int) (total int64, logs []OperationLog, err error) {
	query := r.db.WithContext(ctx).Model(&OperationLog{})
	if f.UserID != "" {
		query = query.Where("user_id = ?", f.UserID)
	}
	if f.Action != "" {
		query = query.Where("action = ?", f.Action)
	}
	if f.Success != nil {
		query = query.Where("success = ?", *f.Success)
	}
	if f.OpType > 0 {
		query = query.Where("type = ?", f.OpType)
	}
	if f.StartDate != "" {
		query = query.Where("created_at >= ?", f.StartDate)
	}
	if f.EndDate != "" {
		query = query.Where("created_at <= ?", f.EndDate+" 23:59:59")
	}

	if err := query.Count(&total).Error; err != nil {
		return 0, nil, err
	}
	err = query.Order("created_at desc").Offset((page - 1) * size).Limit(size).Find(&logs).Error
	return
}

// ---------- 清理 ----------

// BatchDeleteTable 分批删除过期数据，避免大表锁
func (r *LogRepo) BatchDeleteTable(ctx context.Context, table string, cutoff time.Time) error {
	const limit = 1000
	for {
		res := r.db.WithContext(ctx).Exec(fmt.Sprintf(
			"DELETE FROM %s WHERE created_at < ? AND ctid IN (SELECT ctid FROM %s WHERE created_at < ? LIMIT %d)",
			table, table, limit,
		), cutoff, cutoff)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return nil
		}
	}
}
