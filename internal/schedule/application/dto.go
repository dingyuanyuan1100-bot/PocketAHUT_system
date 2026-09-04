package application

type TaskConfigResponse struct {
	TaskType             string   `json:"task_type"`
	Enabled              bool     `json:"enabled"`
	WindowStartMinute    int      `json:"window_start_minute"`
	WindowEndMinute      int      `json:"window_end_minute"`
	CheckIntervalMinutes int      `json:"check_interval_minutes"`
	AirRemindThreshold   *float64 `json:"air_remind_threshold,omitempty"`
	RoomRemindThreshold  *float64 `json:"room_remind_threshold,omitempty"`
}

type ListTasksResponse struct {
	Tasks []TaskConfigResponse `json:"tasks"`
}

type UpsertElectricityRequest struct {
	Enabled              bool     `json:"enabled"`
	WindowStartMinute    int      `json:"window_start_minute" binding:"required,min=0,max=1439"`
	WindowEndMinute      int      `json:"window_end_minute" binding:"required,min=1,max=1440"`
	CheckIntervalMinutes int      `json:"check_interval_minutes" binding:"required,min=1"`
	AirRemindThreshold   *float64 `json:"air_remind_threshold,omitempty" binding:"omitempty,min=0"`
	RoomRemindThreshold  *float64 `json:"room_remind_threshold,omitempty" binding:"omitempty,min=0"`
}

type UpsertGradeRequest struct {
	Enabled              bool `json:"enabled"`
	WindowStartMinute    int  `json:"window_start_minute" binding:"required,min=0,max=1439"`
	WindowEndMinute      int  `json:"window_end_minute" binding:"required,min=1,max=1440"`
	CheckIntervalMinutes int  `json:"check_interval_minutes" binding:"required,min=1"`
}
