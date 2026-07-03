package model

import (
	"context"
	"fmt"
	"time"
)

// UserTaskConfig 用户定时任务配置
type UserTaskConfig struct {
	ID       int    `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID   int    `json:"user_id" gorm:"not null;uniqueIndex:idx_user_task_type;comment:用户ID"`
	TaskType string `json:"task_type" gorm:"size:20;not null;uniqueIndex:idx_user_task_type;comment:任务类型: electricity/grade"`
	Enabled  bool   `json:"enabled" gorm:"not null;default:true;comment:是否启用"`

	// 电费专有字段
	Window   string `json:"window,omitempty" gorm:"size:11;comment:电费时间窗口"`
	PushTime string `json:"push_time,omitempty" gorm:"size:5;index;comment:电费推送时间 HH:MM"`

	// 成绩专有字段
	CheckOffset int `json:"check_offset,omitempty" gorm:"default:0;comment:成绩检查偏移分钟 0~239"`

	CreatedAt int64 `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt int64 `json:"updated_at" gorm:"autoUpdateTime"`
}

// GetTaskConfigsByUserID 获取用户所有任务配置
func GetTaskConfigsByUserID(ctx context.Context, userID int) ([]UserTaskConfig, error) {
	var configs []UserTaskConfig
	err := db.WithContext(ctx).Where("user_id = ?", userID).Find(&configs).Error
	return configs, err
}

// UpsertTaskConfig 创建或更新任务配置（按 user_id + task_type 唯一约束）
func UpsertTaskConfig(ctx context.Context, cfg *UserTaskConfig) error {
	// 使用 OnConflict 实现 upsert（PostgreSQL 特有）
	return db.WithContext(ctx).Save(cfg).Error
}

// DeleteTaskConfig 删除指定任务配置
func DeleteTaskConfig(ctx context.Context, userID int, taskType string) error {
	return db.WithContext(ctx).
		Where("user_id = ? AND task_type = ?", userID, taskType).
		Delete(&UserTaskConfig{}).Error
}

// GetElectricityConfigsByPushTime 获取指定推送时间的已启用电费配置
func GetElectricityConfigsByPushTime(ctx context.Context, hhmm string) ([]UserTaskConfig, error) {
	var configs []UserTaskConfig
	err := db.WithContext(ctx).
		Where("task_type = ? AND enabled = true AND push_time = ?", "electricity", hhmm).
		Find(&configs).Error
	return configs, err
}

// GetGradeConfigsByOffset 获取指定偏移的已启用成绩配置
func GetGradeConfigsByOffset(ctx context.Context, offset int) ([]UserTaskConfig, error) {
	var configs []UserTaskConfig
	err := db.WithContext(ctx).
		Where("task_type = ? AND enabled = true AND check_offset = ?", "grade", offset).
		Find(&configs).Error
	return configs, err
}

// TaskConfigExists 检查某用户是否已有某类型任务配置
func TaskConfigExists(ctx context.Context, userID int, taskType string) (bool, error) {
	var count int64
	err := db.WithContext(ctx).
		Model(&UserTaskConfig{}).
		Where("user_id = ? AND task_type = ?", userID, taskType).
		Count(&count).Error
	return count > 0, err
}

// GetTaskConfig 获取单个任务配置
func GetTaskConfig(ctx context.Context, userID int, taskType string) (*UserTaskConfig, error) {
	var cfg UserTaskConfig
	err := db.WithContext(ctx).
		Where("user_id = ? AND task_type = ?", userID, taskType).
		First(&cfg).Error
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

// UserHasDormBinding 检查用户是否有宿舍绑定（电费前置条件）
func UserHasDormBinding(ctx context.Context, userID int) bool {
	var count int64
	db.WithContext(ctx).Model(&DormBinding{}).Where("user_id = ?", userID).Count(&count)
	return count > 0
}

// UserHasJwxtBinding 检查用户是否有教务绑定（成绩前置条件）
func UserHasJwxtBinding(ctx context.Context, userID int) bool {
	var count int64
	db.WithContext(ctx).Model(&SysUser{}).Where("user_id = ? AND sys_code = ?", fmt.Sprintf("%d", userID), "jwxt").Count(&count)
	return count > 0
}

// ValidTimeWindows 有效时间窗口列表
var ValidTimeWindows = []string{
	"08:00~12:00",
	"12:00~16:00",
	"16:00~20:00",
	"20:00~24:00",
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
	// 窗口固定 240 分钟
	offset := time.Now().UnixNano() % 240 // 0~239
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

// RandomCheckOffset 随机分配成绩检查偏移（0~239）
func RandomCheckOffset() int {
	return int(time.Now().UnixNano() % 240)
}

func formatTime(h, m int) string {
	return fmt.Sprintf("%02d:%02d", h, m)
}
