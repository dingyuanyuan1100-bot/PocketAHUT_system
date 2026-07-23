package user

import (
	"fmt"

	"gorm.io/gorm"
)

// UserTaskConfig 用户通用定时任务配置
type UserTaskConfig struct {
	ID                   int    `json:"id" gorm:"primaryKey;autoIncrement;uniqueIndex:idx_user_task_config_id_type"`
	UserID               int    `json:"user_id" gorm:"not null;uniqueIndex:idx_user_task_type;comment:用户ID"`
	TaskType             string `json:"task_type" gorm:"size:20;not null;uniqueIndex:idx_user_task_type;uniqueIndex:idx_user_task_config_id_type;comment:任务类型: electricity/grade"`
	Enabled              bool   `json:"enabled" gorm:"not null;default:true;comment:是否启用"`
	WindowStartMinute    int    `json:"window_start_minute" gorm:"not null;default:480;check:chk_user_task_configs_window_start_minute,window_start_minute >= 0 AND window_start_minute <= 1439;comment:时间窗口开始分钟，范围 0-1439"`
	WindowEndMinute      int    `json:"window_end_minute" gorm:"not null;default:720;check:chk_user_task_configs_window_end_minute,window_end_minute >= 1 AND window_end_minute <= 1440;check:chk_user_task_configs_window_range,window_start_minute < window_end_minute;comment:时间窗口结束分钟，范围 1-1440"`
	CheckIntervalMinutes int    `json:"check_interval_minutes" gorm:"not null;default:1440;check:chk_user_task_configs_check_interval_minutes,check_interval_minutes > 0;comment:检查间隔(分钟)"`
}

// Validate 校验用户任务通用调度配置。
func (c *UserTaskConfig) Validate() error {
	if c.WindowStartMinute < 0 || c.WindowStartMinute > 1439 {
		return fmt.Errorf("window_start_minute must be between 0 and 1439, got %d", c.WindowStartMinute)
	}
	if c.WindowEndMinute < 1 || c.WindowEndMinute > 1440 {
		return fmt.Errorf("window_end_minute must be between 1 and 1440, got %d", c.WindowEndMinute)
	}
	if c.WindowStartMinute >= c.WindowEndMinute {
		return fmt.Errorf("window_start_minute must be less than window_end_minute, got %d >= %d", c.WindowStartMinute, c.WindowEndMinute)
	}
	if c.CheckIntervalMinutes <= 0 {
		return fmt.Errorf("check_interval_minutes must be greater than 0, got %d", c.CheckIntervalMinutes)
	}
	return nil
}

// BeforeSave 在 GORM 写入前进行数据库层模型校验。
func (c *UserTaskConfig) BeforeSave(tx *gorm.DB) error {
	return c.Validate()
}

// UserElectricityTaskConfig 用户电费提醒定时任务配置
type UserElectricityTaskConfig struct {
	ID                  int            `json:"id" gorm:"primaryKey;autoIncrement"`
	TaskConfigID        int            `json:"task_config_id" gorm:"not null;uniqueIndex:idx_user_electricity_task_config_id;comment:用户任务配置ID"`
	// TaskType 固定为 electricity，并与 TaskConfigID 组成组合外键引用主表 (ID, TaskType)，
	// 避免电费、成绩等不同子表同时合法引用同一条 UserTaskConfig 主表记录。
	TaskType            string         `json:"task_type" gorm:"size:20;not null;default:electricity;check:chk_user_electricity_task_configs_task_type,task_type = 'electricity';comment:任务类型固定为 electricity"`
	TaskConfig          UserTaskConfig `json:"-" gorm:"foreignKey:TaskConfigID,TaskType;references:ID,TaskType;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	AirRemindThreshold  *float64       `json:"air_remind_threshold,omitempty" gorm:"comment:空调余额告警阈值(A)，为空则走系统默认"`
	RoomRemindThreshold *float64       `json:"room_remind_threshold,omitempty" gorm:"comment:房间余额告警阈值(A)，为空则走系统默认"`
	CreatedAt           int64          `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt           int64          `json:"updated_at" gorm:"autoUpdateTime"`
}

// UserGradeTaskConfig 用户成绩提醒定时任务配置
type UserGradeTaskConfig struct {
	ID           int            `json:"id" gorm:"primaryKey;autoIncrement"`
	TaskConfigID int            `json:"task_config_id" gorm:"not null;uniqueIndex:idx_user_grade_task_config_id;comment:用户任务配置ID"`
	// TaskType 固定为 grade，并与 TaskConfigID 组成组合外键引用主表 (ID, TaskType)，
	// 避免电费、成绩等不同子表同时合法引用同一条 UserTaskConfig 主表记录。
	TaskType     string         `json:"task_type" gorm:"size:20;not null;default:grade;check:chk_user_grade_task_configs_task_type,task_type = 'grade';comment:任务类型固定为 grade"`
	TaskConfig   UserTaskConfig `json:"-" gorm:"foreignKey:TaskConfigID,TaskType;references:ID,TaskType;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	CreatedAt    int64          `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    int64          `json:"updated_at" gorm:"autoUpdateTime"`
}

// UserTaskRuntime 用户任务运行状态，记录调度器状态
type UserTaskRuntime struct {
	ID            int            `json:"id" gorm:"primaryKey;autoIncrement"`
	TaskConfigID  int            `json:"task_config_id" gorm:"not null;uniqueIndex:idx_user_task_runtime_task_config_id;comment:用户任务配置ID"`
	TaskConfig    UserTaskConfig `json:"-" gorm:"foreignKey:TaskConfigID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	LastRunAt     int64          `json:"last_run_at" gorm:"index;comment:上次运行时间"`
	NextRunAt     int64          `json:"next_run_at" gorm:"index;comment:下次运行时间"`
	LastSuccessAt int64          `json:"last_success_at" gorm:"comment:上次成功时间"`
	LastError     string         `json:"last_error,omitempty" gorm:"size:512;comment:最后一次错误"`
	FailCount     int            `json:"fail_count" gorm:"not null;default:0;comment:连续失败次数"`
	CreatedAt     int64          `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     int64          `json:"updated_at" gorm:"autoUpdateTime"`
}
