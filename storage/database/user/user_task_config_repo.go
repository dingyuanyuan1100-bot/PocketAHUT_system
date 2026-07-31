package user

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	TaskTypeElectricity = "electricity"
	TaskTypeGrade       = "grade"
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

// GetTaskConfig 获取单个任务配置
func (r UserTaskConfigRepo) GetTaskConfig(ctx context.Context, userID int, taskType string) (*UserTaskConfig, error) {
	var cfg UserTaskConfig
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND task_type = ?", userID, taskType).
		First(&cfg).Error
	if err != nil {
		return nil, err
	}
	return &cfg, nil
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

// DeleteTaskConfig 删除用户指定类型的任务配置。
func (r UserTaskConfigRepo) DeleteTaskConfig(ctx context.Context, userID int, taskType string) error {
	return deleteTypedTaskConfig(r.db, ctx, userID, taskType)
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
	err := taskScheduleQuery(r.db, ctx).
		Where("utc.enabled = ?", true).
		Order("COALESCE(utr.next_run_at, 0) ASC, utc.id ASC").
		Find(&schedules).Error
	return schedules, err
}

// GetTaskScheduleByID 根据通用任务配置 ID 获取调度器执行所需配置和运行状态。
func (r UserTaskConfigRepo) GetTaskScheduleByID(ctx context.Context, taskConfigID int) (*UserTaskSchedule, error) {
	var schedule UserTaskSchedule
	err := taskScheduleQuery(r.db, ctx).
		Where("utc.id = ?", taskConfigID).
		Take(&schedule).Error
	if err != nil {
		return nil, err
	}
	return &schedule, nil
}

// EnsureTaskRuntime 初始化单个任务运行状态；若记录已存在则不覆盖已有运行信息，仅在 next_run_at 为 0 时补齐。
func (r UserTaskConfigRepo) EnsureTaskRuntime(ctx context.Context, taskConfigID int, nextRunAt int64) error {
	return ensureTaskRuntime(r.db.WithContext(ctx), TaskRuntimeSeed{
		TaskConfigID: taskConfigID,
		NextRunAt:    nextRunAt,
	})
}

// EnsureTaskRuntimes 批量初始化任务运行状态，供调度器启动时补齐缺失 runtime。
func (r UserTaskConfigRepo) EnsureTaskRuntimes(ctx context.Context, seeds []TaskRuntimeSeed) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, seed := range seeds {
			if err := ensureTaskRuntime(tx, seed); err != nil {
				return err
			}
		}
		return nil
	})
}

// UpdateTaskRuntimeNextRunAt 更新任务下次运行时间；runtime 不存在时自动创建。
func (r UserTaskConfigRepo) UpdateTaskRuntimeNextRunAt(ctx context.Context, taskConfigID int, nextRunAt int64) error {
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "task_config_id"}},
			DoUpdates: clause.Assignments(map[string]any{
				"next_run_at": nextRunAt,
			}),
		}).
		Create(&UserTaskRuntime{
			TaskConfigID: taskConfigID,
			NextRunAt:    nextRunAt,
		}).Error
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
			Columns:   []clause.Column{{Name: "task_config_id"}},
			DoUpdates: clause.Assignments(assignments),
		}).
		Create(&runtime).Error
}

// CreateElectricityTask 创建电费任务配置
func (r UserElectricityTaskConfigRepo) CreateElectricityTask(ctx context.Context, input UserElectricityTaskCreate) error {
	return r.createElectricityTaskConfig(ctx, &UserTaskConfig{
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

// GetElectricityTaskConfig 获取用户电费任务配置查询结果
func (r UserElectricityTaskConfigRepo) GetElectricityTaskConfig(ctx context.Context, userID int) (*UserElectricityTaskResult, error) {
	var cfg UserElectricityTaskResult
	err := electricityTaskConfigQuery(r.db, ctx).
		Where("utc.user_id = ?", userID).
		First(&cfg).Error
	if err != nil {
		return nil, err
	}
	return &cfg, nil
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

// DeleteElectricityTaskConfig 删除用户电费任务配置
func (r UserElectricityTaskConfigRepo) DeleteElectricityTaskConfig(ctx context.Context, userID int) error {
	return deleteTypedTaskConfig(r.db, ctx, userID, TaskTypeElectricity)
}

// CreateGradeTask 创建成绩任务配置
func (r UserGradeTaskConfigRepo) CreateGradeTask(ctx context.Context, input UserGradeTaskCreate) error {
	return r.createGradeTaskConfig(ctx, &UserTaskConfig{
		UserID:               input.UserID,
		Enabled:              input.Enabled,
		WindowStartMinute:    input.WindowStartMinute,
		WindowEndMinute:      input.WindowEndMinute,
		CheckIntervalMinutes: input.CheckIntervalMinutes,
	}, &UserGradeTaskConfig{})
}

// GetGradeTaskConfig 获取用户成绩任务配置查询结果
func (r UserGradeTaskConfigRepo) GetGradeTaskConfig(ctx context.Context, userID int) (*UserGradeTaskResult, error) {
	var cfg UserGradeTaskResult
	err := gradeTaskConfigQuery(r.db, ctx).
		Where("utc.user_id = ?", userID).
		First(&cfg).Error
	if err != nil {
		return nil, err
	}
	return &cfg, nil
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

// DeleteGradeTaskConfig 删除用户成绩任务配置
func (r UserGradeTaskConfigRepo) DeleteGradeTaskConfig(ctx context.Context, userID int) error {
	return deleteTypedTaskConfig(r.db, ctx, userID, TaskTypeGrade)
}

// createElectricityTaskConfig 在事务中创建通用任务配置和电费任务详情配置。
func (r UserElectricityTaskConfigRepo) createElectricityTaskConfig(ctx context.Context, taskCfg *UserTaskConfig, elecCfg *UserElectricityTaskConfig) error {
	taskCfg.TaskType = TaskTypeElectricity
	if err := taskCfg.Validate(); err != nil {
		return err
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(taskCfg).Error; err != nil {
			return err
		}
		elecCfg.TaskConfigID = taskCfg.ID
		elecCfg.TaskType = TaskTypeElectricity
		return tx.Create(elecCfg).Error
	})
}

// upsertElectricityTaskConfig 在事务中创建或更新通用任务配置和电费任务详情配置。
func (r UserElectricityTaskConfigRepo) upsertElectricityTaskConfig(ctx context.Context, taskCfg *UserTaskConfig, elecCfg *UserElectricityTaskConfig) error {
	taskCfg.TaskType = TaskTypeElectricity
	if err := taskCfg.Validate(); err != nil {
		return err
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing UserTaskConfig
		if err := tx.Where("user_id = ? AND task_type = ?", taskCfg.UserID, TaskTypeElectricity).First(&existing).Error; err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}

			if err := tx.Create(taskCfg).Error; err != nil {
				return err
			}
			elecCfg.TaskConfigID = taskCfg.ID
			elecCfg.TaskType = TaskTypeElectricity
			return tx.Create(elecCfg).Error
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

		elecCfg.TaskConfigID = existing.ID
		elecCfg.TaskType = TaskTypeElectricity
		return tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "task_config_id"}},
			DoUpdates: clause.Assignments(map[string]any{
				"air_remind_threshold":  elecCfg.AirRemindThreshold,
				"room_remind_threshold": elecCfg.RoomRemindThreshold,
			}),
		}).Create(elecCfg).Error
	})
}

// createGradeTaskConfig 在事务中创建通用任务配置和成绩任务详情配置。
func (r UserGradeTaskConfigRepo) createGradeTaskConfig(ctx context.Context, taskCfg *UserTaskConfig, gradeCfg *UserGradeTaskConfig) error {
	taskCfg.TaskType = TaskTypeGrade
	if err := taskCfg.Validate(); err != nil {
		return err
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(taskCfg).Error; err != nil {
			return err
		}
		gradeCfg.TaskConfigID = taskCfg.ID
		gradeCfg.TaskType = TaskTypeGrade
		return tx.Create(gradeCfg).Error
	})
}

// upsertGradeTaskConfig 在事务中创建或更新通用任务配置和成绩任务详情配置。
func (r UserGradeTaskConfigRepo) upsertGradeTaskConfig(ctx context.Context, taskCfg *UserTaskConfig, gradeCfg *UserGradeTaskConfig) error {
	taskCfg.TaskType = TaskTypeGrade
	if err := taskCfg.Validate(); err != nil {
		return err
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing UserTaskConfig
		if err := tx.Where("user_id = ? AND task_type = ?", taskCfg.UserID, TaskTypeGrade).First(&existing).Error; err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}

			if err := tx.Create(taskCfg).Error; err != nil {
				return err
			}
			gradeCfg.TaskConfigID = taskCfg.ID
			gradeCfg.TaskType = TaskTypeGrade
			return tx.Create(gradeCfg).Error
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

		gradeCfg.TaskConfigID = existing.ID
		gradeCfg.TaskType = TaskTypeGrade
		return tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "task_config_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"task_type"}),
		}).Create(gradeCfg).Error
	})
}

// electricityTaskConfigQuery 构造电费任务配置联表查询，只选择对外结果 DTO 需要的字段。
func electricityTaskConfigQuery(db *gorm.DB, ctx context.Context) *gorm.DB {
	return db.WithContext(ctx).
		Table("user_task_configs AS utc").
		Select(`
			utc.enabled,
			utc.window_start_minute,
			utc.window_end_minute,
			utc.check_interval_minutes,
			uetc.air_remind_threshold,
			uetc.room_remind_threshold
		`).
		Joins("INNER JOIN user_electricity_task_configs AS uetc ON uetc.task_config_id = utc.id").
		Where("utc.task_type = ?", TaskTypeElectricity)
}

// gradeTaskConfigQuery 构造成绩任务配置联表查询，只选择对外结果 DTO 需要的字段。
func gradeTaskConfigQuery(db *gorm.DB, ctx context.Context) *gorm.DB {
	return db.WithContext(ctx).
		Table("user_task_configs AS utc").
		Select(`
			utc.enabled,
			utc.window_start_minute,
			utc.window_end_minute,
			utc.check_interval_minutes
		`).
		Joins("INNER JOIN user_grade_task_configs AS ugtc ON ugtc.task_config_id = utc.id").
		Where("utc.task_type = ?", TaskTypeGrade)
}

// taskScheduleQuery 构造调度器所需的通用任务配置 + runtime + 电费阈值投影查询。
func taskScheduleQuery(db *gorm.DB, ctx context.Context) *gorm.DB {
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

func ensureTaskRuntime(db *gorm.DB, seed TaskRuntimeSeed) error {
	return db.
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "task_config_id"}},
			DoUpdates: clause.Assignments(map[string]any{
				"next_run_at": gorm.Expr("CASE WHEN user_task_runtimes.next_run_at = 0 THEN ? ELSE user_task_runtimes.next_run_at END", seed.NextRunAt),
			}),
		}).
		Create(&UserTaskRuntime{
			TaskConfigID: seed.TaskConfigID,
			NextRunAt:    seed.NextRunAt,
		}).Error
}

// deleteTypedTaskConfig 删除指定任务类型的通用任务配置；详情配置和运行状态依赖数据库外键级联删除。
// 记录不存在时视为删除成功。
func deleteTypedTaskConfig(db *gorm.DB, ctx context.Context, userID int, taskType string) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cfg UserTaskConfig
		if err := tx.Where("user_id = ? AND task_type = ?", userID, taskType).First(&cfg).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil
			}
			return err
		}

		return tx.Delete(&UserTaskConfig{}, cfg.ID).Error
	})
}
