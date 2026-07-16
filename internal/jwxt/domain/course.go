package domain

// JwxtTextbookItem 教材信息条目
type JwxtTextbookItem struct {
	CourseName   string `json:"course_name"`   // 课程名称
	ISBN         string `json:"isbn"`          // ISBN书号
	TextbookName string `json:"textbook_name"` // 教材名称
	Edition      string `json:"edition"`       // 版次
	Publisher    string `json:"publisher"`     // 出版社
	Remark       string `json:"remark"`        // 备注
	Teacher      string `json:"teacher"`       // 上课教师
	OrderStatus  string `json:"order_status"`  // 征订状态
}

// JwxtTrainingPlanItem 培养方案课程条目
type JwxtTrainingPlanItem struct {
	CourseSystem string `json:"course_system"` // 课程体系 (通识教育/专业教育/专业选修课等)
	CourseID     string `json:"course_id"`     // 课程编号
	CourseName   string `json:"course_name"`   // 课程名称
	Completion   string `json:"completion"`    // 完成情况 (已修(XX) 或空)
	CourseNature string `json:"course_nature"` // 课程性质
	CourseAttr   string `json:"course_attr"`   // 课程属性 (必修/选修)
	Credit       string `json:"credit"`        // 学分
	TotalHours   string `json:"total_hours"`   // 总学时
	Semester     string `json:"semester"`      // 开设学期
}
