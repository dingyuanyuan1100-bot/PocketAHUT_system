package domain

// JwxtClassScheduleResponse 课表响应
type JwxtClassScheduleResponse struct {
	CourseName string `json:"course_name"` // 课程名称
	Teacher    string `json:"teacher"`     // 教师
	Weekday    string `json:"weekday"`     // 星期
	Section    string `json:"section"`     // 节次（第1,2节 / 第3,4节...）
	WeekRange  string `json:"week_range"`  // 周次
	ClassRoom  string `json:"class_room"`  // 教室
}

// JwxtCourseItem 周课表中某一门课
type JwxtCourseItem struct {
	DayOfWeek  int    `json:"day_of_week"` // 星期（1=星期一 ... 7=星期日）
	CourseName string `json:"course_name"` // 课程名称
	ClassRoom  string `json:"class_room"`  // 上课地点
	Section    string `json:"section"`     // 节次（第1,2节 / 第3,4节...）
}
