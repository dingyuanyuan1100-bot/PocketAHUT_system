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

// ---------- 日志查询 ----------

// LoginLogFilter 登录日志查询过滤条件
// 设计原因：字段与 OperationLogFilter 同构但含义不同，保持独立类型避免误用。
type LoginLogFilter struct {
	UserID    string
	Success   *int
	LoginType int
	StartDate string
	EndDate   string
}

// OperationLogFilter 操作日志查询过滤条件
type OperationLogFilter struct {
	UserID    string
	Action    string
	Success   *int
	OpType    int
	StartDate string
	EndDate   string
}

// listLogs 通用分页查询：应用 filter 构建查询，统计总数后分页取数。
// 供 ListLoginLogs / ListOperationLogs 复用，避免两套相同分页逻辑。
func listLogs[T any](db *gorm.DB, model T, applyFilter func(*gorm.DB) *gorm.DB, page, size int) (total int64, logs []T, err error) {
	query := db.Model(&model)
	query = applyFilter(query)
	if err := query.Count(&total).Error; err != nil {
		return 0, nil, err
	}
	err = query.Order("created_at desc").Offset((page - 1) * size).Limit(size).Find(&logs).Error
	return
}

func (r *LogRepo) ListLoginLogs(ctx context.Context, f LoginLogFilter, page, size int) (total int64, logs []LoginLog, err error) {
	return listLogs(r.db.WithContext(ctx), LoginLog{}, func(q *gorm.DB) *gorm.DB {
		if f.UserID != "" {
			q = q.Where("user_id = ?", f.UserID)
		}
		if f.Success != nil {
			q = q.Where("success = ?", *f.Success)
		}
		if f.LoginType > 0 {
			q = q.Where("type = ?", f.LoginType)
		}
		if f.StartDate != "" {
			q = q.Where("created_at >= ?", f.StartDate)
		}
		if f.EndDate != "" {
			q = q.Where("created_at <= ?", f.EndDate+" 23:59:59")
		}
		return q
	}, page, size)
}

func (r *LogRepo) ListOperationLogs(ctx context.Context, f OperationLogFilter, page, size int) (total int64, logs []OperationLog, err error) {
	return listLogs(r.db.WithContext(ctx), OperationLog{}, func(q *gorm.DB) *gorm.DB {
		if f.UserID != "" {
			q = q.Where("user_id = ?", f.UserID)
		}
		if f.Action != "" {
			q = q.Where("action = ?", f.Action)
		}
		if f.Success != nil {
			q = q.Where("success = ?", *f.Success)
		}
		if f.OpType > 0 {
			q = q.Where("type = ?", f.OpType)
		}
		if f.StartDate != "" {
			q = q.Where("created_at >= ?", f.StartDate)
		}
		if f.EndDate != "" {
			q = q.Where("created_at <= ?", f.EndDate+" 23:59:59")
		}
		return q
	}, page, size)
}

// checkLogTable 校验日志表名白名单，防止动态表名被外部输入注入
func checkLogTable(table string) error {
	switch table {
	case "login_logs", "operation_logs":
		return nil
	default:
		return fmt.Errorf("非法的日志表名: %s", table)
	}
}

// batchDeleteTable 分批删除指定表（可选 type 过滤）的过期数据，避免大表锁。
// 基于主键 id 分批删除，保证子查询结果确定且稳定。logType 为 nil 时不加类型条件。
func (r *LogRepo) batchDeleteTable(ctx context.Context, table string, logType *int, cutoff time.Time) error {
	if err := checkLogTable(table); err != nil {
		return err
	}

	const limit = 1000
	typeCond, args := "", []any{cutoff}
	if logType != nil {
		// type 条件同时出现在外层 DELETE 与子查询，参数各需一次
		typeCond = "type = ? AND "
		args = []any{*logType, *logType, cutoff}
	}

	for {
		res := r.db.WithContext(ctx).Exec(fmt.Sprintf(
			"DELETE FROM %s WHERE "+typeCond+"id IN (SELECT id FROM %s WHERE "+typeCond+"created_at < ? ORDER BY id LIMIT %d)",
			table, table, limit,
		), args...)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return nil
		}
	}
}

// BatchDeleteTable 分批删除过期数据，避免大表锁
func (r *LogRepo) BatchDeleteTable(ctx context.Context, table string, cutoff time.Time) error {
	return r.batchDeleteTable(ctx, table, nil, cutoff)
}

// BatchDeleteByType 分批删除指定类型的过期数据，避免大表锁
func (r *LogRepo) BatchDeleteByType(ctx context.Context, table string, logType int, cutoff time.Time) error {
	return r.batchDeleteTable(ctx, table, &logType, cutoff)
}
