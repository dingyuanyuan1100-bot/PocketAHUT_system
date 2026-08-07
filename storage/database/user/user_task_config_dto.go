package user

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

// UserTaskSchedule 用户任务调度器内部投影，包含通用配置和运行状态。
type UserTaskSchedule struct {
	TaskConfigID         int      `json:"task_config_id"`
	UserID               int      `json:"user_id"`
	TaskType             string   `json:"task_type"`
	Enabled              bool     `json:"enabled"`
	WindowStartMinute    int      `json:"window_start_minute"`
	WindowEndMinute      int      `json:"window_end_minute"`
	CheckIntervalMinutes int      `json:"check_interval_minutes"`
	LastRunAt            int64    `json:"last_run_at"`
	NextRunAt            int64    `json:"next_run_at"`
	LastSuccessAt        int64    `json:"last_success_at"`
	LastError            string   `json:"last_error,omitempty"`
	FailCount            int      `json:"fail_count"`
	// 电费阈值(左连接 user_electricity_task_configs,成绩任务为 nil),避免每次执行额外查询
	AirRemindThreshold  *float64 `json:"air_remind_threshold,omitempty"`
	RoomRemindThreshold *float64 `json:"room_remind_threshold,omitempty"`
}

// TaskRuntimeSeed 用户任务运行状态初始化参数。
type TaskRuntimeSeed struct {
	TaskConfigID int   `json:"task_config_id"`
	NextRunAt    int64 `json:"next_run_at"`
}

// TaskRuntimeUpdate 用户任务执行完成后的运行状态更新参数。
type TaskRuntimeUpdate struct {
	TaskConfigID  int    `json:"task_config_id"`
	LastRunAt     int64  `json:"last_run_at"`
	NextRunAt     int64  `json:"next_run_at"`
	LastSuccessAt int64  `json:"last_success_at"`
	LastError     string `json:"last_error,omitempty"`
	Success       bool   `json:"success"`
}


