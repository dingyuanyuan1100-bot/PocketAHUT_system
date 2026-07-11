package application

// UpsertElectricityRequest 创建/更新电费提醒任务配置请求
type UpsertElectricityRequest struct {
	Enabled bool   `json:"enabled"`
	Window  string `json:"window"`
}

// UpsertGradeRequest 创建/更新成绩提醒任务配置请求
type UpsertGradeRequest struct {
	Enabled bool `json:"enabled"`
}
