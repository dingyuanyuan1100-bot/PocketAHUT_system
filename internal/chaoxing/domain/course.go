package domain

// ChaoxingCourse 学习通课程
type ChaoxingCourse struct {
	CourseID string `json:"courseId"`
	ClazzID  string `json:"clazzId"`
	CPI      string `json:"cpi"`
	Name     string `json:"name"`
}

// CoursesResponse 课程列表响应
type CoursesResponse struct {
	Success bool             `json:"success"`
	Courses []ChaoxingCourse `json:"courses"`
	Count   int              `json:"count"`
	Message string           `json:"message,omitempty"`
}
