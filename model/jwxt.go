package model

// JwxtBindResponse 教务系统绑定响应
type JwxtBindResponse struct {
	SysCode  string `json:"sys_code"`
	Username string `json:"username"`
	Message  string `json:"message"`
	BindTime int64  `json:"bind_time"`
}

// JwxtBindStatus 教务系统绑定状态
type JwxtBindStatus struct {
	Bound      bool   `json:"bound"`
	SysCode    string `json:"sys_code"`
	Username   string `json:"username"`
	CreatedAt  int    `json:"created_at"`
	LastUsedAt int    `json:"last_used_at"`
}

// JwxtGradeQueryRequest 成绩查询请求
type JwxtGradeQueryRequest struct {
	Semester string `form:"semester"` // 开课学期，如 2024-2025-1
	Course   string `form:"course"`   // 课程名称，支持模糊查询
	Type string `form:"type"` // 查询类型，可选值为：必修、选修
}

// JwxtGrade 成绩信息
type JwxtGrade struct {
	Semester     string `json:"semester"`      // 开课学期
	CourseCode   string `json:"course_code"`   // 课程编号
	CourseName   string `json:"course_name"`   // 课程名称
	GroupName    string `json:"group_name"`    // 分组名
	Score        string `json:"score"`         // 成绩
	ScoreFlag    string `json:"score_flag"`    // 成绩标识
	Credit       string `json:"credit"`        // 学分
	Hours        string `json:"hours"`         // 总学时
	GPA          string `json:"gpa"`           // 绩点
	MakeupTerm   string `json:"makeup_term"`   // 补重学期
	ExamType     string `json:"exam_type"`     // 考核方式
	ExamNature   string `json:"exam_nature"`   // 考试性质
	CourseAttr   string `json:"course_attr"`   // 课程属性
	CourseNature string `json:"course_nature"` // 课程性质
	ElectiveType string `json:"elective_type"` // 通选课类别
}
