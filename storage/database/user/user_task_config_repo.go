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

// GetElectricityTaskConfig 获取用户电费任务配置（通用配置 + 电费配置）
func (r UserElectricityTaskConfigRepo) GetElectricityTaskConfig(ctx context.Context, userID int) (*UserElectricityTaskConfigWithTask, error) {
	var cfg UserElectricityTaskConfigWithTask
	err := electricityTaskConfigQuery(r.db, ctx).
		Where("utc.user_id = ?", userID).
		First(&cfg).Error
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

// GetElectricityConfigsByPushTime 获取指定推送时间的已启用电费配置
func (r UserElectricityTaskConfigRepo) GetElectricityConfigsByPushTime(ctx context.Context, hhmm string) ([]UserElectricityTaskConfigWithTask, error) {
	var configs []UserElectricityTaskConfigWithTask
	err := electricityTaskConfigQuery(r.db, ctx).
		Where("utc.enabled = ? AND uetc.push_time = ?", true, hhmm).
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
			Update("enabled", taskCfg.Enabled).Error; err != nil {
			return err
		}

		return tx.Model(&UserElectricityTaskConfig{}).
			Where("task_config_id = ?", existing.ID).
			Updates(map[string]any{
				"window":                 elecCfg.Window,
				"push_time":              elecCfg.PushTime,
				"air_remind_threshold":   elecCfg.AirRemindThreshold,
				"room_remind_threshold":  elecCfg.RoomRemindThreshold,
			}).Error
	})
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

// GetGradeTaskConfig 获取用户成绩任务配置（通用配置 + 成绩配置）
func (r UserGradeTaskConfigRepo) GetGradeTaskConfig(ctx context.Context, userID int) (*UserGradeTaskConfigWithTask, error) {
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
		Where("utc.enabled = ? AND (ugtc.updated_at + ugtc.check_offset * 60) <= ?", true, nowUnix).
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
			Update("enabled", taskCfg.Enabled).Error; err != nil {
			return err
		}

		return tx.Model(&UserGradeTaskConfig{}).
			Where("task_config_id = ?", existing.ID).
			Updates(map[string]any{
				"check_offset": gradeCfg.CheckOffset,
			}).Error
	})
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
			uetc.id AS electricity_config_id,
			uetc.task_config_id,
			uetc.window,
			uetc.push_time,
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
			ugtc.id AS grade_config_id,
			ugtc.task_config_id,
			ugtc.check_offset,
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
	for _, w := range ValidTimeWindows {
		if w == window {
			return true
		}
	}
	return false
}

// RandomPushTimeInWindow 在窗口内随机分配一个推送时间
func RandomPushTimeInWindow(window string) string {
	offset := time.Now().UnixNano() % 240
	startHour := 0

	switch window {
	case "08:00~12:00":
		startHour = 8
	case "12:00~16:00":
		startHour = 12
	case "16:00~20:00":
		startHour = 16
	case "20:00~24:00":
		startHour = 20
	}

	totalMinutes := startHour*60 + int(offset)
	h := totalMinutes / 60
	m := totalMinutes % 60
	return formatTime(h, m)
}

// DefaultGradeInterval 随机分配成绩检查间隔（180~300 分钟，即 3~5 小时）
func DefaultGradeInterval() int {
	return 180 + int(time.Now().UnixNano()%121)
}

func formatTime(h, m int) string {
	return fmt.Sprintf("%02d:%02d", h, m)
}
