package domain

// ChaoxingWork 学习通作业项
type ChaoxingWork struct {
	WorkName   string `json:"work_name"`
	TimeLeft   string `json:"time_left"`
	WorkStatus string `json:"work_status"`
	TaskRefID  string `json:"task_ref_id,omitempty"` // 作业 ID（task-list 接口返回，可用于跳转详情）
}

// CourseWorkDetail 指定课程的作业列表（来自 task-list 接口）
type CourseWorkDetail struct {
	CourseID string         `json:"course_id"`
	ClassName string        `json:"class_name"`
	CPI      string         `json:"cpi"`
	Works    []ChaoxingWork `json:"works"`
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
