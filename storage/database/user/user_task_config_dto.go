package user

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
