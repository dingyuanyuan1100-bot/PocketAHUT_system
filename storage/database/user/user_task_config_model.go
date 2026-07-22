package user

// UserTaskConfig 用户定时任务配置
type UserTaskConfig struct {
	ID       int    `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID   int    `json:"user_id" gorm:"not null;uniqueIndex:idx_user_task_type;comment:用户ID"`
	TaskType string `json:"task_type" gorm:"size:20;not null;uniqueIndex:idx_user_task_type;comment:任务类型: electricity/grade"`
	Enabled  bool   `json:"enabled" gorm:"not null;default:true;comment:是否启用"`

	// 电费专有字段
	Window               string   `json:"window,omitempty" gorm:"size:11;comment:电费时间窗口"`
	PushTime             string   `json:"push_time,omitempty" gorm:"size:5;index;comment:电费推送时间 HH:MM"`
	AirRemindThreshold   *float64 `json:"air_remind_threshold,omitempty" gorm:"comment:空调余额告警阈值(A)，为空则走系统默认"`
	RoomRemindThreshold  *float64 `json:"room_remind_threshold,omitempty" gorm:"comment:房间余额告警阈值(A)，为空则走系统默认"`

	// 成绩专有字段
	CheckOffset int `json:"check_offset,omitempty" gorm:"default:180;comment:成绩检查间隔（分钟），首次启用时 3~5 小时随机"`

	CreatedAt int64 `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt int64 `json:"updated_at" gorm:"autoUpdateTime"`
}

// ValidTimeWindows 有效时间窗口列表
var ValidTimeWindows = []string{
	"08:00~12:00",
	"12:00~16:00",
	"16:00~20:00",
	"20:00~24:00",
}
