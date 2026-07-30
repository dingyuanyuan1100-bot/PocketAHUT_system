package domain

// ChaoxingWork 学习通作业项
type ChaoxingWork struct {
	WorkName   string `json:"work_name"`
	TimeLeft   string `json:"time_left"`
	WorkStatus string `json:"work_status"`
}

// CourseWork 课程及其作业列表
type CourseWork struct {
	Name  string         `json:"name"`
	Works []ChaoxingWork `json:"works"`
}

// WorksResponse 作业查询响应
type WorksResponse struct {
	Success bool         `json:"success"`
	Result  []CourseWork `json:"result"`
	Message string       `json:"message,omitempty"`
}
