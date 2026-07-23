package user

// UserTaskConfig 用户通用定时任务配置
type UserTaskConfig struct {
	ID       int    `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID   int    `json:"user_id" gorm:"not null;uniqueIndex:idx_user_task_type;comment:用户ID"`
	TaskType string `json:"task_type" gorm:"size:20;not null;uniqueIndex:idx_user_task_type;comment:任务类型: electricity/grade"`
	Enabled  bool   `json:"enabled" gorm:"not null;default:true;comment:是否启用"`
}

// UserElectricityTaskConfigWithTask 用户电费任务配置联合查询结果
type UserElectricityTaskConfigWithTask struct {
	ID                  int      `json:"id"`
	UserID              int      `json:"user_id"`
	TaskType            string   `json:"task_type"`
	Enabled             bool     `json:"enabled"`
	ElectricityConfigID int      `json:"electricity_config_id"`
	TaskConfigID        int      `json:"task_config_id"`
	Window              string   `json:"window,omitempty"`
	PushTime            string   `json:"push_time,omitempty"`
	AirRemindThreshold  *float64 `json:"air_remind_threshold,omitempty"`
	RoomRemindThreshold *float64 `json:"room_remind_threshold,omitempty"`
	CreatedAt           int64    `json:"created_at"`
	UpdatedAt           int64    `json:"updated_at"`
}

// UserGradeTaskConfigWithTask 用户成绩任务配置联合查询结果
type UserGradeTaskConfigWithTask struct {
	ID            int    `json:"id"`
	UserID        int    `json:"user_id"`
	TaskType      string `json:"task_type"`
	Enabled       bool   `json:"enabled"`
	GradeConfigID int    `json:"grade_config_id"`
	TaskConfigID  int    `json:"task_config_id"`
	CheckOffset   int    `json:"check_offset"`
	CreatedAt     int64  `json:"created_at"`
	UpdatedAt     int64  `json:"updated_at"`
}

// UserElectricityTaskConfig 用户电费提醒定时任务配置
type UserElectricityTaskConfig struct {
	ID                  int      `json:"id" gorm:"primaryKey;autoIncrement"`
	TaskConfigID        int      `json:"task_config_id" gorm:"not null;uniqueIndex:idx_user_electricity_task_config_id;comment:用户任务配置ID"`
	TaskConfig          UserTaskConfig `json:"-" gorm:"foreignKey:TaskConfigID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Window              string   `json:"window,omitempty" gorm:"size:11;comment:电费时间窗口"`
	PushTime            string   `json:"push_time,omitempty" gorm:"size:5;index;comment:电费推送时间 HH:MM"`
	AirRemindThreshold  *float64 `json:"air_remind_threshold,omitempty" gorm:"comment:空调余额告警阈值(A)，为空则走系统默认"`
	RoomRemindThreshold *float64 `json:"room_remind_threshold,omitempty" gorm:"comment:房间余额告警阈值(A)，为空则走系统默认"`
	CreatedAt           int64    `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt           int64    `json:"updated_at" gorm:"autoUpdateTime"`
}

// UserGradeTaskConfig 用户成绩提醒定时任务配置
type UserGradeTaskConfig struct {
	ID           int            `json:"id" gorm:"primaryKey;autoIncrement"`
	TaskConfigID int            `json:"task_config_id" gorm:"not null;uniqueIndex:idx_user_grade_task_config_id;comment:用户任务配置ID"`
	TaskConfig   UserTaskConfig `json:"-" gorm:"foreignKey:TaskConfigID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	CheckOffset  int            `json:"check_offset" gorm:"not null;default:180;comment:成绩检查间隔（分钟）"`
	CreatedAt    int64          `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    int64          `json:"updated_at" gorm:"autoUpdateTime"`
}

// UserTaskRuntime 用户任务运行状态，记录调度器状态
type UserTaskRuntime struct {
	ID            int            `json:"id" gorm:"primaryKey;autoIncrement"`
	TaskConfigID  int            `json:"task_config_id" gorm:"not null;uniqueIndex:idx_user_task_runtime_task_config_id;comment:用户任务配置ID"`
	TaskConfig    UserTaskConfig `json:"-" gorm:"foreignKey:TaskConfigID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	LastRunAt     int64          `json:"last_run_at" gorm:"index;comment:上次运行时间"`
	NextRunAt     int64          `json:"next_run_at" gorm:"index;comment:下次运行时间"`
	LastSuccessAt int64          `json:"last_success_at" gorm:"comment:上次成功时间"`
	LastError     string         `json:"last_error,omitempty" gorm:"size:512;comment:最后一次错误"`
	FailCount     int            `json:"fail_count" gorm:"not null;default:0;comment:连续失败次数"`
	CreatedAt     int64          `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     int64          `json:"updated_at" gorm:"autoUpdateTime"`
}

// ValidTimeWindows 有效时间窗口列表
var ValidTimeWindows = []string{
	"08:00~12:00",
	"12:00~16:00",
	"16:00~20:00",
	"20:00~24:00",
}
