package application

// UpsertElectricityRequest 创建/更新电费提醒任务配置请求
type UpsertElectricityRequest struct {
	Enabled              bool     `json:"enabled"`
	Window               string   `json:"window"`
	AirRemindThreshold   *float64 `json:"air_remind_threshold,omitempty"`
	RoomRemindThreshold  *float64 `json:"room_remind_threshold,omitempty"`
}

// UpsertGradeRequest 创建/更新成绩提醒任务配置请求
type UpsertGradeRequest struct {
	Enabled bool `json:"enabled"`
}
