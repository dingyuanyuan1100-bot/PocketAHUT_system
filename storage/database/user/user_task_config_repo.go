package user

import (
	"context"
	"fmt"
	"time"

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

func NewUserTaskConfigRepo(db *gorm.DB) UserTaskConfigRepo {
	return UserTaskConfigRepo{db}
}

func NewUserElectricityTaskConfigRepo(db *gorm.DB) UserElectricityTaskConfigRepo {
	return UserElectricityTaskConfigRepo{db}
}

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

// CreateTaskConfig 创建通用任务配置
func (r UserTaskConfigRepo) CreateTaskConfig(ctx context.Context, cfg *UserTaskConfig) error {
	return r.db.WithContext(ctx).Create(cfg).Error
}

// UpdateTaskConfigByUserAndType 按用户和任务类型更新通用任务配置
func (r UserTaskConfigRepo) UpdateTaskConfigByUserAndType(ctx context.Context, cfg *UserTaskConfig) error {
	return r.db.WithContext(ctx).
		Model(&UserTaskConfig{}).
		Where("user_id = ? AND task_type = ?", cfg.UserID, cfg.TaskType).
		Updates(map[string]any{
			"enabled":                cfg.Enabled,
			"window_start_minute":    cfg.WindowStartMinute,
			"window_end_minute":      cfg.WindowEndMinute,
			"check_interval_minutes": cfg.CheckIntervalMinutes,
		}).Error
}

// DeleteTaskConfig 删除指定用户的指定任务配置
func (r UserTaskConfigRepo) DeleteTaskConfig(ctx context.Context, userID int, taskType string) error {
	switch taskType {
	case TaskTypeElectricity:
		return deleteTypedTaskConfig(r.db, ctx, userID, taskType, &UserElectricityTaskConfig{})
	case TaskTypeGrade:
		return deleteTypedTaskConfig(r.db, ctx, userID, taskType, &UserGradeTaskConfig{})
	default:
		return gorm.ErrRecordNotFound
	}
}

// CreateElectricityTaskConfig 创建电费任务配置
func (r UserElectricityTaskConfigRepo) CreateElectricityTaskConfig(ctx context.Context, taskCfg *UserTaskConfig, elecCfg *UserElectricityTaskConfig) error {
	taskCfg.TaskType = TaskTypeElectricity
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(taskCfg).Error; err != nil {
			return err
		}
		elecCfg.TaskConfigID = taskCfg.ID
		return tx.Create(elecCfg).Error
	})
}

// CreateElectricityTask 创建电费任务配置
func (r UserElectricityTaskConfigRepo) CreateElectricityTask(ctx context.Context, input UserElectricityTaskCreate) error {
	return r.CreateElectricityTaskConfig(ctx, &UserTaskConfig{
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

// GetElectricityTaskConfigWithTask 获取电费任务内部投影
func (r UserElectricityTaskConfigRepo) GetElectricityTaskConfigWithTask(ctx context.Context, userID int) (*UserElectricityTaskConfigWithTask, error) {
	var cfg UserElectricityTaskConfigWithTask
	err := electricityTaskConfigQuery(r.db, ctx).
		Where("utc.user_id = ?", userID).
		First(&cfg).Error
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

// GetElectricityConfigsByPushTime 获取当前分钟处于执行窗口内的已启用电费配置
func (r UserElectricityTaskConfigRepo) GetElectricityConfigsByPushTime(ctx context.Context, hhmm string) ([]UserElectricityTaskConfigWithTask, error) {
	minute, err := parseHHMMToMinute(hhmm)
	if err != nil {
		return nil, err
	}

	var configs []UserElectricityTaskConfigWithTask
	err = electricityTaskConfigQuery(r.db, ctx).
		Where("utc.enabled = ? AND utc.window_start_minute <= ? AND utc.window_end_minute > ?", true, minute, minute).
		Find(&configs).Error
	return configs, err
}

// UpdateElectricityTaskConfig 更新电费任务配置
func (r UserElectricityTaskConfigRepo) UpdateElectricityTaskConfig(ctx context.Context, taskCfg *UserTaskConfig, elecCfg *UserElectricityTaskConfig) error {
	taskCfg.TaskType = TaskTypeElectricity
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

// UpdateElectricityTask 更新电费任务配置
func (r UserElectricityTaskConfigRepo) UpdateElectricityTask(ctx context.Context, input UserElectricityTaskUpdate) error {
	return r.UpdateElectricityTaskConfig(ctx, &UserTaskConfig{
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

// UpsertElectricityTask 创建或更新电费任务配置
func (r UserElectricityTaskConfigRepo) UpsertElectricityTask(ctx context.Context, input UserElectricityTaskCreate) error {
	_, err := r.GetElectricityTaskConfigWithTask(ctx, input.UserID)
	if err == nil {
		return r.UpdateElectricityTask(ctx, UserElectricityTaskUpdate(input))
	}
	if err != gorm.ErrRecordNotFound {
		return err
	}
	return r.CreateElectricityTask(ctx, input)
}

// DeleteElectricityTaskConfig 删除用户电费任务配置
func (r UserElectricityTaskConfigRepo) DeleteElectricityTaskConfig(ctx context.Context, userID int) error {
	return deleteTypedTaskConfig(r.db, ctx, userID, TaskTypeElectricity, &UserElectricityTaskConfig{})
}

// CreateGradeTaskConfig 创建成绩任务配置
func (r UserGradeTaskConfigRepo) CreateGradeTaskConfig(ctx context.Context, taskCfg *UserTaskConfig, gradeCfg *UserGradeTaskConfig) error {
	taskCfg.TaskType = TaskTypeGrade
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(taskCfg).Error; err != nil {
			return err
		}
		gradeCfg.TaskConfigID = taskCfg.ID
		return tx.Create(gradeCfg).Error
	})
}

// CreateGradeTask 创建成绩任务配置
func (r UserGradeTaskConfigRepo) CreateGradeTask(ctx context.Context, input UserGradeTaskCreate) error {
	return r.CreateGradeTaskConfig(ctx, &UserTaskConfig{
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

// GetGradeTaskConfigWithTask 获取成绩任务内部投影
func (r UserGradeTaskConfigRepo) GetGradeTaskConfigWithTask(ctx context.Context, userID int) (*UserGradeTaskConfigWithTask, error) {
	var cfg UserGradeTaskConfigWithTask
	err := gradeTaskConfigQuery(r.db, ctx).
		Where("utc.user_id = ?", userID).
		First(&cfg).Error
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

// GetEnabledGradeConfigs 获取所有已启用的成绩配置
func (r UserGradeTaskConfigRepo) GetEnabledGradeConfigs(ctx context.Context) ([]UserGradeTaskConfigWithTask, error) {
	var configs []UserGradeTaskConfigWithTask
	err := gradeTaskConfigQuery(r.db, ctx).
		Where("utc.enabled = ?", true).
		Find(&configs).Error
	return configs, err
}

// GetDueGradeConfigs 获取已到期需要检查的成绩配置（SQL 层过滤，避免全表扫描）
func (r UserGradeTaskConfigRepo) GetDueGradeConfigs(ctx context.Context, nowUnix int64) ([]UserGradeTaskConfigWithTask, error) {
	var configs []UserGradeTaskConfigWithTask
	err := gradeTaskConfigQuery(r.db, ctx).
		Where("utc.enabled = ? AND (ugtc.updated_at + utc.check_interval_minutes * 60) <= ?", true, nowUnix).
		Find(&configs).Error
	return configs, err
}

// UpdateGradeTaskConfig 更新成绩任务配置
func (r UserGradeTaskConfigRepo) UpdateGradeTaskConfig(ctx context.Context, taskCfg *UserTaskConfig, gradeCfg *UserGradeTaskConfig) error {
	taskCfg.TaskType = TaskTypeGrade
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

// UpdateGradeTask 更新成绩任务配置
func (r UserGradeTaskConfigRepo) UpdateGradeTask(ctx context.Context, input UserGradeTaskUpdate) error {
	return r.UpdateGradeTaskConfig(ctx, &UserTaskConfig{
		UserID:               input.UserID,
		Enabled:              input.Enabled,
		WindowStartMinute:    input.WindowStartMinute,
		WindowEndMinute:      input.WindowEndMinute,
		CheckIntervalMinutes: input.CheckIntervalMinutes,
	}, &UserGradeTaskConfig{})
}

// UpsertGradeTask 创建或更新成绩任务配置
func (r UserGradeTaskConfigRepo) UpsertGradeTask(ctx context.Context, input UserGradeTaskCreate) error {
	_, err := r.GetGradeTaskConfigWithTask(ctx, input.UserID)
	if err == nil {
		return r.UpdateGradeTask(ctx, UserGradeTaskUpdate(input))
	}
	if err != gorm.ErrRecordNotFound {
		return err
	}
	return r.CreateGradeTask(ctx, input)
}

// UpdateGradeTaskCheckTime 更新成绩任务的上次检查时间（updated_at）
func (r UserGradeTaskConfigRepo) UpdateGradeTaskCheckTime(ctx context.Context, taskConfigID int) error {
	return r.db.WithContext(ctx).
		Model(&UserGradeTaskConfig{}).
		Where("task_config_id = ?", taskConfigID).
		UpdateColumn("updated_at", time.Now().Unix()).Error
}

// DeleteGradeTaskConfig 删除用户成绩任务配置
func (r UserGradeTaskConfigRepo) DeleteGradeTaskConfig(ctx context.Context, userID int) error {
	return deleteTypedTaskConfig(r.db, ctx, userID, TaskTypeGrade, &UserGradeTaskConfig{})
}

func electricityTaskConfigQuery(db *gorm.DB, ctx context.Context) *gorm.DB {
	return db.WithContext(ctx).
		Table("user_task_configs AS utc").
		Select(`
			utc.id,
			utc.user_id,
			utc.task_type,
			utc.enabled,
			utc.window_start_minute,
			utc.window_end_minute,
			utc.check_interval_minutes,
			uetc.id AS electricity_config_id,
			uetc.task_config_id,
			uetc.air_remind_threshold,
			uetc.room_remind_threshold,
			uetc.created_at,
			uetc.updated_at
		`).
		Joins("INNER JOIN user_electricity_task_configs AS uetc ON uetc.task_config_id = utc.id").
		Where("utc.task_type = ?", TaskTypeElectricity)
}

func gradeTaskConfigQuery(db *gorm.DB, ctx context.Context) *gorm.DB {
	return db.WithContext(ctx).
		Table("user_task_configs AS utc").
		Select(`
			utc.id,
			utc.user_id,
			utc.task_type,
			utc.enabled,
			utc.window_start_minute,
			utc.window_end_minute,
			utc.check_interval_minutes,
			ugtc.id AS grade_config_id,
			ugtc.task_config_id,
			ugtc.created_at,
			ugtc.updated_at
		`).
		Joins("INNER JOIN user_grade_task_configs AS ugtc ON ugtc.task_config_id = utc.id").
		Where("utc.task_type = ?", TaskTypeGrade)
}

func deleteTypedTaskConfig(db *gorm.DB, ctx context.Context, userID int, taskType string, detailModel any) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cfg UserTaskConfig
		if err := tx.Where("user_id = ? AND task_type = ?", userID, taskType).First(&cfg).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil
			}
			return err
		}

		if err := tx.Where("task_config_id = ?", cfg.ID).Delete(detailModel).Error; err != nil {
			return err
		}
		return tx.Delete(&UserTaskConfig{}, cfg.ID).Error
	})
}

// IsValidWindow 检查窗口是否合法
func IsValidWindow(window string) bool {
	_, _, ok := WindowMinutesByLabel(window)
	return ok
}

// RandomPushTimeInWindow 在窗口内随机分配一个推送时间
func RandomPushTimeInWindow(window string) string {
	start, end, ok := WindowMinutesByLabel(window)
	if !ok || end <= start {
		start, end = 480, 720
	}
	offset := int(time.Now().UnixNano() % int64(end-start))
	totalMinutes := start + offset
	h := totalMinutes / 60
	m := totalMinutes % 60
	return formatTime(h, m)
}

// WindowMinutesByLabel 将窗口文本转换为起止分钟
func WindowMinutesByLabel(window string) (int, int, bool) {
	switch window {
	case "08:00~12:00":
		return 480, 720, true
	case "12:00~16:00":
		return 720, 960, true
	case "16:00~20:00":
		return 960, 1200, true
	case "20:00~24:00":
		return 1200, 1440, true
	default:
		return 0, 0, false
	}
}

// IsValidWindowMinutes 检查窗口分钟数是否合法
func IsValidWindowMinutes(start, end int) bool {
	return start >= 0 && start < 1440 && end > start && end <= 1440
}

// DefaultGradeInterval 随机分配成绩检查间隔（180~300 分钟，即 3~5 小时）
func DefaultGradeInterval() int {
	return 180 + int(time.Now().UnixNano()%121)
}

func formatTime(h, m int) string {
	return fmt.Sprintf("%02d:%02d", h, m)
}

func parseHHMMToMinute(hhmm string) (int, error) {
	var h, m int
	if _, err := fmt.Sscanf(hhmm, "%02d:%02d", &h, &m); err != nil {
		return 0, err
	}
	if h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, fmt.Errorf("invalid HH:MM: %s", hhmm)
	}
	return h*60 + m, nil
}
