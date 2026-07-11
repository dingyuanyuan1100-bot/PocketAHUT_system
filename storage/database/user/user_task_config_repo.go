package user

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type UserTaskConfigRepo struct {
	db *gorm.DB
}

func NewUserTaskConfigRepo(db *gorm.DB) UserTaskConfigRepo {
	return UserTaskConfigRepo{db}
}

// GetTaskConfigsByUserID 获取用户所有任务配置
func (r UserTaskConfigRepo) GetTaskConfigsByUserID(ctx context.Context, userID int) ([]UserTaskConfig, error) {
	var configs []UserTaskConfig
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&configs).Error
	return configs, err
}

// UpsertTaskConfig 创建或更新任务配置（按 user_id + task_type 唯一约束）
func (r UserTaskConfigRepo) UpsertTaskConfig(ctx context.Context, cfg *UserTaskConfig) error {
	return r.db.WithContext(ctx).Save(cfg).Error
}

// DeleteTaskConfig 删除指定任务配置
func (r UserTaskConfigRepo) DeleteTaskConfig(ctx context.Context, userID int, taskType string) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND task_type = ?", userID, taskType).
		Delete(&UserTaskConfig{}).Error
}

// GetElectricityConfigsByPushTime 获取指定推送时间的已启用电费配置
func (r UserTaskConfigRepo) GetElectricityConfigsByPushTime(ctx context.Context, hhmm string) ([]UserTaskConfig, error) {
	var configs []UserTaskConfig
	err := r.db.WithContext(ctx).
		Where("task_type = ? AND enabled = true AND push_time = ?", "electricity", hhmm).
		Find(&configs).Error
	return configs, err
}

// GetEnabledGradeConfigs 获取所有已启用的成绩配置
func (r UserTaskConfigRepo) GetEnabledGradeConfigs(ctx context.Context) ([]UserTaskConfig, error) {
	var configs []UserTaskConfig
	err := r.db.WithContext(ctx).
		Where("task_type = ? AND enabled = true", "grade").
		Find(&configs).Error
	return configs, err
}

// GetDueGradeConfigs 获取已到期需要检查的成绩配置（SQL 层过滤，避免全表扫描）
// nowUnix: 当前 Unix 时间戳，用于与 updated_at + check_offset*60 比较
func (r UserTaskConfigRepo) GetDueGradeConfigs(ctx context.Context, nowUnix int64) ([]UserTaskConfig, error) {
	var configs []UserTaskConfig
	err := r.db.WithContext(ctx).
		Where("task_type = ? AND enabled = true AND (updated_at + check_offset * 60) <= ?", "grade", nowUnix).
		Find(&configs).Error
	return configs, err
}

// UpdateTaskConfigCheckTime 更新成绩任务的上次检查时间（updated_at）
func (r UserTaskConfigRepo) UpdateTaskConfigCheckTime(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).
		Model(&UserTaskConfig{}).
		Where("id = ?", id).
		UpdateColumn("updated_at", time.Now().Unix()).Error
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
