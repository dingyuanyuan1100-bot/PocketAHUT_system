package user

import (
	"context"
	"errors"
	"time"

	"github.com/domye/campus/pkg/dbutil"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	TaskTypeElectricity = "electricity"
	TaskTypeGrade       = "grade"

	// colTaskConfigID user_task_runtimes 及各任务配置表关联 user_task_configs 的外键列名。
	colTaskConfigID = "task_config_id"
)

// IsValidTaskType 判断任务类型是否为系统支持的定时任务类型。
func IsValidTaskType(taskType string) bool {
	switch taskType {
	case TaskTypeElectricity, TaskTypeGrade:
		return true
	default:
		return false
	}
}

type UserTaskConfigRepo struct {
	db *gorm.DB
}

type UserElectricityTaskConfigRepo struct {
	db *gorm.DB
}

type UserGradeTaskConfigRepo struct {
	db *gorm.DB
}

// NewUserTaskConfigRepo 创建通用任务配置仓储。
func NewUserTaskConfigRepo(db *gorm.DB) UserTaskConfigRepo {
	return UserTaskConfigRepo{db}
}

// NewUserElectricityTaskConfigRepo 创建电费任务配置仓储。
func NewUserElectricityTaskConfigRepo(db *gorm.DB) UserElectricityTaskConfigRepo {
	return UserElectricityTaskConfigRepo{db}
}

// NewUserGradeTaskConfigRepo 创建成绩任务配置仓储。
func NewUserGradeTaskConfigRepo(db *gorm.DB) UserGradeTaskConfigRepo {
	return UserGradeTaskConfigRepo{db}
}

// GetTaskConfigsByUserID 获取用户所有任务配置
func (r UserTaskConfigRepo) GetTaskConfigsByUserID(ctx context.Context, userID int) ([]UserTaskConfig, error) {
	var configs []UserTaskConfig
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("id ASC").
		Find(&configs).Error
	return configs, err
}

// GetTaskConfig 获取单个任务配置（未命中返回 dbutil.ErrNotFound）。
func (r UserTaskConfigRepo) GetTaskConfig(ctx context.Context, userID int, taskType string) (*UserTaskConfig, error) {
	return dbutil.FirstRecord[UserTaskConfig](r.db.WithContext(ctx).
		Where("user_id = ? AND task_type = ?", userID, taskType))
}

// GetTaskConfigID 仅返回任务配置 ID，供 handler 保存成功后刷新调度队列使用(轻量查询)。
func (r UserTaskConfigRepo) GetTaskConfigID(ctx context.Context, userID int, taskType string) (int, error) {
	var id int
	err := r.db.WithContext(ctx).
		Model(&UserTaskConfig{}).
		Select("id").
		Where("user_id = ? AND task_type = ?", userID, taskType).
		Scan(&id).Error
	return id, err
}

// DeleteTaskConfig 删除用户指定类型的任务配置；记录不存在时视为删除成功。
func (r UserTaskConfigRepo) DeleteTaskConfig(ctx context.Context, userID int, taskType string) error {
	return buildTaskConfigDelete(r.db.WithContext(ctx), userID, taskType).Error
}

// DisableTaskConfig 禁用指定任务配置(连续失败自动禁用场景)。
func (r UserTaskConfigRepo) DisableTaskConfig(ctx context.Context, taskConfigID int) error {
	return r.db.WithContext(ctx).
		Model(&UserTaskConfig{}).
		Where("id = ?", taskConfigID).
		Update("enabled", false).Error
}

// ListEnabledTaskSchedules 获取所有启用任务的调度配置和运行状态，供调度器初始化内存执行列表。
func (r UserTaskConfigRepo) ListEnabledTaskSchedules(ctx context.Context) ([]UserTaskSchedule, error) {
	var schedules []UserTaskSchedule
	err := taskScheduleQuery(ctx, r.db).
		Where("utc.enabled = ?", true).
		Order("COALESCE(utr.next_run_at, 0) ASC, utc.id ASC").
		Find(&schedules).Error
	return schedules, err
}

// GetTaskScheduleByID 根据通用任务配置 ID 获取调度器执行所需配置和运行状态。
func (r UserTaskConfigRepo) GetTaskScheduleByID(ctx context.Context, taskConfigID int) (*UserTaskSchedule, error) {
	var schedule UserTaskSchedule
	err := taskScheduleQuery(ctx, r.db).
		Where("utc.id = ?", taskConfigID).
		Take(&schedule).Error
	if err != nil {
		return nil, err
	}
	return &schedule, nil
}

const taskRuntimeBatchSize = 100

// EnsureTaskRuntimes 批量初始化任务运行状态，供调度器启动时补齐缺失 runtime。
// 支持并发调用：冲突和 next_run_at 保留规则由 PostgreSQL 原子处理。
func (r UserTaskConfigRepo) EnsureTaskRuntimes(ctx context.Context, seeds []TaskRuntimeSeed) error {
	if len(seeds) == 0 {
		return nil
	}

	runtimes := make([]UserTaskRuntime, 0, len(seeds))
	for _, seed := range mergeTaskRuntimeSeeds(seeds) {
		runtimes = append(runtimes, UserTaskRuntime{
			TaskConfigID: seed.TaskConfigID,
			NextRunAt:    seed.NextRunAt,
		})
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return buildTaskRuntimeBatchUpsert(tx).Create(&runtimes).Error
	})
}

// UpdateTaskRuntimeNextRunAt 更新任务下次运行时间；runtime 不存在时自动创建。
func (r UserTaskConfigRepo) UpdateTaskRuntimeNextRunAt(ctx context.Context, taskConfigID int, nextRunAt int64) error {
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: colTaskConfigID}},
			DoUpdates: clause.Assignments(map[string]any{
				"next_run_at": nextRunAt,
			}),
		}).
		Create(&UserTaskRuntime{
			TaskConfigID: taskConfigID,
			NextRunAt:    nextRunAt,
		}).Error
}

// ClaimTaskRun 原子领取一次任务执行权：仅当 next_run_at 仍等于期望值时推进到新值。
// 多实例部署下保证同一窗口的任务只被一个实例执行；返回 false 表示已被其他实例
// 领取或已被配置刷新取代，调用方应跳过本次执行（不得再写运行状态）。
// expectedNextRunAt 取自加载时的 next_run_at，newNextRunAt 为推进后的下次执行时间。
func (r UserTaskConfigRepo) ClaimTaskRun(ctx context.Context, taskConfigID int, expectedNextRunAt, newNextRunAt int64) (bool, error) {
	res := r.db.WithContext(ctx).Model(&UserTaskRuntime{}).
		Where("task_config_id = ? AND next_run_at = ?", taskConfigID, expectedNextRunAt).
		Updates(map[string]any{
			"next_run_at": newNextRunAt,
			"last_run_at": time.Now().Unix(),
		})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected == 1, nil
}

// UpdateTaskRuntimeAfterRun 在任务执行完成后更新运行状态；无论执行成功或失败都会更新 last_run_at 和 next_run_at。
func (r UserTaskConfigRepo) UpdateTaskRuntimeAfterRun(ctx context.Context, input TaskRuntimeUpdate) error {
	runtime := UserTaskRuntime{
		TaskConfigID:  input.TaskConfigID,
		LastRunAt:     input.LastRunAt,
		NextRunAt:     input.NextRunAt,
		LastSuccessAt: input.LastSuccessAt,
		LastError:     input.LastError,
	}

	assignments := map[string]any{
		"last_run_at": input.LastRunAt,
		"next_run_at": input.NextRunAt,
	}
	if input.Success {
		runtime.LastError = ""
		runtime.FailCount = 0
		assignments["last_success_at"] = input.LastSuccessAt
		assignments["last_error"] = ""
		assignments["fail_count"] = 0
	} else {
		runtime.FailCount = 1
		assignments["last_error"] = input.LastError
		assignments["fail_count"] = gorm.Expr("user_task_runtimes.fail_count + 1")
	}

	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: colTaskConfigID}},
			DoUpdates: clause.Assignments(assignments),
		}).
		Create(&runtime).Error
}

// GetElectricityTaskConfig 获取电费任务详情配置。
func (r UserElectricityTaskConfigRepo) GetElectricityTaskConfig(ctx context.Context, taskConfigID int) (*UserElectricityTaskConfig, error) {
	return dbutil.FirstRecord[UserElectricityTaskConfig](r.db.WithContext(ctx).Where("task_config_id = ?", taskConfigID))
}

// UpsertElectricityTask 创建或更新电费任务配置。
func (r UserElectricityTaskConfigRepo) UpsertElectricityTask(ctx context.Context, input UserElectricityTaskUpdate) error {
	return r.upsertElectricityTaskConfig(ctx, &UserTaskConfig{
		UserID:               input.UserID,
		Enabled:              input.Enabled,
		WindowStartMinute:    input.WindowStartMinute,
		WindowEndMinute:      input.WindowEndMinute,
		CheckIntervalMinutes: input.CheckIntervalMinutes,
	}, &UserElectricityTaskConfig{
		AirRemindThreshold:  input.AirRemindThreshold,
		RoomRemindThreshold: input.RoomRemindThreshold,
	})
}

// UpsertGradeTask 创建或更新成绩任务配置。
func (r UserGradeTaskConfigRepo) UpsertGradeTask(ctx context.Context, input UserGradeTaskUpdate) error {
	return r.upsertGradeTaskConfig(ctx, &UserTaskConfig{
		UserID:               input.UserID,
		Enabled:              input.Enabled,
		WindowStartMinute:    input.WindowStartMinute,
		WindowEndMinute:      input.WindowEndMinute,
		CheckIntervalMinutes: input.CheckIntervalMinutes,
	}, &UserGradeTaskConfig{})
}

// upsertTaskConfigWithDetail 在事务中创建或更新通用任务配置和详情配置。
// detailUpsert 负责在事务中写入详情行（创建或 upsert），taskConfigID 已填充。
func upsertTaskConfigWithDetail(ctx context.Context, db *gorm.DB, taskCfg *UserTaskConfig, detailUpsert func(tx *gorm.DB, taskConfigID int) error) error {
	if err := taskCfg.Validate(); err != nil {
		return err
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 事务内「存在则更新、否则创建」的分支判断，不是单记录查询：未命中是正常分支，
		// 故显式按 ORM 哨兵分派，而非走 dbutil.FirstRecord（那个契约把未命中当业务错误返回）。
		var existing UserTaskConfig
		err := tx.Where("user_id = ? AND task_type = ?", taskCfg.UserID, taskCfg.TaskType).
			First(&existing).Error // dbutil:allow-raw-first
		if err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			if err := tx.Create(taskCfg).Error; err != nil {
				return err
			}
			return detailUpsert(tx, taskCfg.ID)
		}

		if err := tx.Model(&UserTaskConfig{}).
			Where("id = ?", existing.ID).
			Updates(map[string]any{
				"enabled":                taskCfg.Enabled,
				"window_start_minute":    taskCfg.WindowStartMinute,
				"window_end_minute":      taskCfg.WindowEndMinute,
				"check_interval_minutes": taskCfg.CheckIntervalMinutes,
			}).Error; err != nil {
			return err
		}
		return detailUpsert(tx, existing.ID)
	})
}

// upsertElectricityTaskConfig 在事务中创建或更新通用任务配置和电费任务详情配置。
func (r UserElectricityTaskConfigRepo) upsertElectricityTaskConfig(ctx context.Context, taskCfg *UserTaskConfig, elecCfg *UserElectricityTaskConfig) error {
	taskCfg.TaskType = TaskTypeElectricity
	return upsertTaskConfigWithDetail(ctx, r.db, taskCfg, func(tx *gorm.DB, taskConfigID int) error {
		elecCfg.TaskConfigID = taskConfigID
		elecCfg.TaskType = TaskTypeElectricity
		return tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: colTaskConfigID}},
			DoUpdates: clause.Assignments(map[string]any{
				"air_remind_threshold":  elecCfg.AirRemindThreshold,
				"room_remind_threshold": elecCfg.RoomRemindThreshold,
			}),
		}).Create(elecCfg).Error
	})
}

// upsertGradeTaskConfig 在事务中创建或更新通用任务配置和成绩任务详情配置。
func (r UserGradeTaskConfigRepo) upsertGradeTaskConfig(ctx context.Context, taskCfg *UserTaskConfig, gradeCfg *UserGradeTaskConfig) error {
	taskCfg.TaskType = TaskTypeGrade
	return upsertTaskConfigWithDetail(ctx, r.db, taskCfg, func(tx *gorm.DB, taskConfigID int) error {
		gradeCfg.TaskConfigID = taskConfigID
		gradeCfg.TaskType = TaskTypeGrade
		return tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: colTaskConfigID}},
			DoUpdates: clause.AssignmentColumns([]string{"task_type"}),
		}).Create(gradeCfg).Error
	})
}

// taskScheduleQuery 构造调度器所需的通用任务配置 + runtime + 电费阈值投影查询。
func taskScheduleQuery(ctx context.Context, db *gorm.DB) *gorm.DB {
	return db.WithContext(ctx).
		Table("user_task_configs AS utc").
		Select(`
			utc.id AS task_config_id,
			utc.user_id,
			utc.task_type,
			utc.enabled,
			utc.window_start_minute,
			utc.window_end_minute,
			utc.check_interval_minutes,
			COALESCE(utr.last_run_at, 0) AS last_run_at,
			COALESCE(utr.next_run_at, 0) AS next_run_at,
			COALESCE(utr.last_success_at, 0) AS last_success_at,
			COALESCE(utr.last_error, '') AS last_error,
			COALESCE(utr.fail_count, 0) AS fail_count,
			elec.air_remind_threshold AS air_remind_threshold,
			elec.room_remind_threshold AS room_remind_threshold
		`).
		Joins("LEFT JOIN user_task_runtimes AS utr ON utr.task_config_id = utc.id").
		Joins("LEFT JOIN user_electricity_task_configs AS elec ON elec.task_config_id = utc.id")
}

// buildTaskRuntimeBatchUpsert 使用独立 GORM 语句构造器，支持并发调用。
func buildTaskRuntimeBatchUpsert(db *gorm.DB) *gorm.DB {
	return db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: colTaskConfigID}},
		DoUpdates: clause.Assignments(map[string]any{
			"next_run_at": gorm.Expr("CASE WHEN user_task_runtimes.next_run_at = 0 THEN excluded.next_run_at ELSE user_task_runtimes.next_run_at END"),
		}),
	}).Session(&gorm.Session{CreateBatchSize: taskRuntimeBatchSize})
}

// mergeTaskRuntimeSeeds 只操作局部状态，支持并发调用；调用方不得并发修改 seeds。
func mergeTaskRuntimeSeeds(seeds []TaskRuntimeSeed) []TaskRuntimeSeed {
	merged := make([]TaskRuntimeSeed, 0, len(seeds))
	positions := make(map[int]int, len(seeds))
	for _, seed := range seeds {
		position, exists := positions[seed.TaskConfigID]
		if !exists {
			positions[seed.TaskConfigID] = len(merged)
			merged = append(merged, seed)
			continue
		}
		if merged[position].NextRunAt == 0 && seed.NextRunAt != 0 {
			merged[position].NextRunAt = seed.NextRunAt
		}
	}
	return merged
}

func buildTaskConfigDelete(db *gorm.DB, userID int, taskType string) *gorm.DB {
	return db.Where("user_id = ? AND task_type = ?", userID, taskType).Delete(&UserTaskConfig{})
}
