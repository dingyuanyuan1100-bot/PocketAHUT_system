package user

// UserTaskConfig 用户通用定时任务配置
type UserTaskConfig struct {
	ID                   int    `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID               int    `json:"user_id" gorm:"not null;uniqueIndex:idx_user_task_type;comment:用户ID"`
	TaskType             string `json:"task_type" gorm:"size:20;not null;uniqueIndex:idx_user_task_type;comment:任务类型: electricity/grade"`
	Enabled              bool   `json:"enabled" gorm:"not null;default:true;comment:是否启用"`
	WindowStartMinute    int    `json:"window_start_minute" gorm:"not null;default:480;comment:时间窗口开始分钟，范围 0-1439"`
	WindowEndMinute      int    `json:"window_end_minute" gorm:"not null;default:720;comment:时间窗口结束分钟，范围 1-1440"`
	CheckIntervalMinutes int    `json:"check_interval_minutes" gorm:"not null;default:1440;comment:检查间隔(分钟)"`
}

// UserElectricityTaskConfig 用户电费提醒定时任务配置
type UserElectricityTaskConfig struct {
	ID                  int            `json:"id" gorm:"primaryKey;autoIncrement"`
	TaskConfigID        int            `json:"task_config_id" gorm:"not null;uniqueIndex:idx_user_electricity_task_config_id;comment:用户任务配置ID"`
	TaskConfig          UserTaskConfig `json:"-" gorm:"foreignKey:TaskConfigID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	AirRemindThreshold  *float64       `json:"air_remind_threshold,omitempty" gorm:"comment:空调余额告警阈值(A)，为空则走系统默认"`
	RoomRemindThreshold *float64       `json:"room_remind_threshold,omitempty" gorm:"comment:房间余额告警阈值(A)，为空则走系统默认"`
	CreatedAt           int64          `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt           int64          `json:"updated_at" gorm:"autoUpdateTime"`
}

// UserGradeTaskConfig 用户成绩提醒定时任务配置
type UserGradeTaskConfig struct {
	ID           int            `json:"id" gorm:"primaryKey;autoIncrement"`
	TaskConfigID int            `json:"task_config_id" gorm:"not null;uniqueIndex:idx_user_grade_task_config_id;comment:用户任务配置ID"`
	TaskConfig   UserTaskConfig `json:"-" gorm:"foreignKey:TaskConfigID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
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

// ~~~上面是数据库表定义~~~
// ~~~下面是DTO~~~

// TaskScheduleSettings 用户任务通用调度设置
type TaskScheduleSettings struct {
	Enabled              bool `json:"enabled"`
	WindowStartMinute    int  `json:"window_start_minute"`
	WindowEndMinute      int  `json:"window_end_minute"`
	CheckIntervalMinutes int  `json:"check_interval_minutes"`
}

// UserElectricityTaskCreate 用户电费任务创建参数
type UserElectricityTaskCreate struct {
	UserID               int      `json:"-"`
	Enabled              bool     `json:"enabled"`
	WindowStartMinute    int      `json:"window_start_minute"`
	WindowEndMinute      int      `json:"window_end_minute"`
	CheckIntervalMinutes int      `json:"check_interval_minutes"`
	AirRemindThreshold   *float64 `json:"air_remind_threshold,omitempty"`
	RoomRemindThreshold  *float64 `json:"room_remind_threshold,omitempty"`
}

// UserElectricityTaskUpdate 用户电费任务更新参数
type UserElectricityTaskUpdate = UserElectricityTaskCreate

// UserElectricityTaskResult 用户电费任务配置查询结果，面向业务调用方，不暴露配置表主键
type UserElectricityTaskResult struct {
	TaskScheduleSettings
	AirRemindThreshold  *float64 `json:"air_remind_threshold,omitempty"`
	RoomRemindThreshold *float64 `json:"room_remind_threshold,omitempty"`
}

// UserGradeTaskCreate 用户成绩任务创建参数
type UserGradeTaskCreate struct {
	UserID               int  `json:"-"`
	Enabled              bool `json:"enabled"`
	WindowStartMinute    int  `json:"window_start_minute"`
	WindowEndMinute      int  `json:"window_end_minute"`
	CheckIntervalMinutes int  `json:"check_interval_minutes"`
}

// UserGradeTaskUpdate 用户成绩任务更新参数
type UserGradeTaskUpdate = UserGradeTaskCreate

// UserGradeTaskResult 用户成绩任务配置查询结果，面向业务调用方，不暴露配置表主键
type UserGradeTaskResult struct {
	TaskScheduleSettings
}

// UserElectricityTaskConfigWithTask 电费任务仓储内部投影，供调度器等内部流程使用
type UserElectricityTaskConfigWithTask struct {
	ID                   int      `json:"id"`
	UserID               int      `json:"user_id"`
	TaskType             string   `json:"task_type"`
	Enabled              bool     `json:"enabled"`
	WindowStartMinute    int      `json:"window_start_minute"`
	WindowEndMinute      int      `json:"window_end_minute"`
	CheckIntervalMinutes int      `json:"check_interval_minutes"`
	ElectricityConfigID  int      `json:"electricity_config_id"`
	TaskConfigID         int      `json:"task_config_id"`
	AirRemindThreshold   *float64 `json:"air_remind_threshold,omitempty"`
	RoomRemindThreshold  *float64 `json:"room_remind_threshold,omitempty"`
	CreatedAt            int64    `json:"created_at"`
	UpdatedAt            int64    `json:"updated_at"`
}

// UserGradeTaskConfigWithTask 成绩任务仓储内部投影，供调度器等内部流程使用
type UserGradeTaskConfigWithTask struct {
	ID                   int    `json:"id"`
	UserID               int    `json:"user_id"`
	TaskType             string `json:"task_type"`
	Enabled              bool   `json:"enabled"`
	WindowStartMinute    int    `json:"window_start_minute"`
	WindowEndMinute      int    `json:"window_end_minute"`
	CheckIntervalMinutes int    `json:"check_interval_minutes"`
	GradeConfigID        int    `json:"grade_config_id"`
	TaskConfigID         int    `json:"task_config_id"`
	CreatedAt            int64  `json:"created_at"`
	UpdatedAt            int64  `json:"updated_at"`
}
