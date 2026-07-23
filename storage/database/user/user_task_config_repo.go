package user

import (
	"context"

	"gorm.io/gorm"
)

const (
	TaskTypeElectricity = "electricity"
	TaskTypeGrade       = "grade"
)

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

// UpdateElectricityTask 更新电费任务配置
func (r UserElectricityTaskConfigRepo) UpdateElectricityTask(ctx context.Context, input UserElectricityTaskUpdate) error {
	return r.updateElectricityTaskConfig(ctx, &UserTaskConfig{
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

// UpdateGradeTask 更新成绩任务配置
func (r UserGradeTaskConfigRepo) UpdateGradeTask(ctx context.Context, input UserGradeTaskUpdate) error {
	return r.updateGradeTaskConfig(ctx, &UserTaskConfig{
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

// updateElectricityTaskConfig 在事务中更新通用任务配置和电费任务详情配置。
func (r UserElectricityTaskConfigRepo) updateElectricityTaskConfig(ctx context.Context, taskCfg *UserTaskConfig, elecCfg *UserElectricityTaskConfig) error {
	taskCfg.TaskType = TaskTypeElectricity
	if err := taskCfg.Validate(); err != nil {
		return err
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing UserTaskConfig
		if err := tx.Where("user_id = ? AND task_type = ?", taskCfg.UserID, TaskTypeElectricity).First(&existing).Error; err != nil {
			return err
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

		return tx.Model(&UserElectricityTaskConfig{}).
			Where("task_config_id = ?", existing.ID).
			Updates(map[string]any{
				"air_remind_threshold":  elecCfg.AirRemindThreshold,
				"room_remind_threshold": elecCfg.RoomRemindThreshold,
			}).Error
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

// updateGradeTaskConfig 在事务中更新通用任务配置和成绩任务详情配置。
func (r UserGradeTaskConfigRepo) updateGradeTaskConfig(ctx context.Context, taskCfg *UserTaskConfig, gradeCfg *UserGradeTaskConfig) error {
	taskCfg.TaskType = TaskTypeGrade
	if err := taskCfg.Validate(); err != nil {
		return err
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing UserTaskConfig
		if err := tx.Where("user_id = ? AND task_type = ?", taskCfg.UserID, TaskTypeGrade).First(&existing).Error; err != nil {
			return err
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

		return tx.Model(&UserGradeTaskConfig{}).
			Where("task_config_id = ?", existing.ID).
			Updates(gradeCfg).Error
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
