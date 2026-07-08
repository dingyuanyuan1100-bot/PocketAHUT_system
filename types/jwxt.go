package types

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
	Type     string `form:"type"`     // 查询类型，可选值为：必修、选修
}

type JwxtGradeResponse struct {
	SerialNumber string `json:"serial_number"` // 序号
	CourseName   string `json:"course_name"`   // 课程名称
	Score        string `json:"score"`         // 成绩
	ScoreTag     string `json:"score_tag"`     // 成绩标识
	Credit       string `json:"credit"`        // 学分
	TotalHours   string `json:"total_hours"`   // 总学时
	GPA          string `json:"gpa"`           // 绩点
	CourseAttr   string `json:"course_attr"`   // 课程属性
	CourseNature string `json:"course_nature"` // 课程性质
	// 保留字段供内部使用（解析时填充）
	Term         string `json:"-"`
	CourseCode   string `json:"-"`
	GroupName    string `json:"-"`
	RetakeTerm   string `json:"-"`
	ExamMethod   string `json:"-"`
	ExamType     string `json:"-"`
	ElectiveType string `json:"-"`
	Xs0101id     string `json:"-"` // 学生ID，内部缓存使用
	// 成绩明细链接参数（从成绩列的 <a> 链接中提取）
	Jx0404id string `json:"jx0404id,omitempty"` // 教学任务ID
	Cj0708id string `json:"cj0708id,omitempty"` // 成绩记录ID
	Zcj      string `json:"zcj,omitempty"`      // 总成绩（与 score 相同）
}

// JwxtGradeDetailRequest 成绩明细查询请求
// 对应 /kscj/pscj_list.do 接口的参数
type JwxtGradeDetailRequest struct {
	Jx0404id string `form:"jx0404id"` // 教学任务ID
	Cj0708id string `form:"cj0708id"` // 成绩记录ID
	Zcj      string `form:"zcj"`      // 总成绩
}

// JwxtGradeDetailResponse 成绩明细响应
type JwxtGradeDetailResponse struct {
	FinalExamScore    string `json:"final_exam_score"`    // 期末成绩
	FinalExamRatio    string `json:"final_exam_ratio"`    // 期末成绩比例
	LabScore          string `json:"lab_score"`           // 实验成绩
	LabRatio          string `json:"lab_ratio"`           // 实验成绩比例
	RegularScore      string `json:"regular_score"`       // 平时成绩
	RegularRatio      string `json:"regular_ratio"`       // 平时成绩比例
	TotalScore        string `json:"total_score"`         // 总成绩
}

// JwxtExamScheduleRequest 考试安排请求
type JwxtExamScheduleRequest struct {
	Semester string `form:"semester"` // 开课学期，如 2024-2025-1
}

// ExamScheduleVO 考试安排 VO
type JwxtExamScheduleResponse struct {
	CourseName string `json:"course_name"` // 课程名称
	Teacher    string `json:"teacher"`     // 授课教师
	ExamTime   string `json:"exam_time"`   // 考试时间
	ExamRoom   string `json:"exam_room"`   // 考场
	SeatNum    string `json:"seat_num"`    // 座位号
}

// JwxtExamClassRequest 考试安排请求
type JwxtClassScheduleRequest struct {
	Semester string `form:"semester"` // 开课学期，如 2024-2025-1
}

// JwxtWeeklyScheduleRequest 按日期查询周课表请求
type JwxtWeeklyScheduleRequest struct {
	Rq string `form:"rq"` // 日期，如 2026-06-11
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

// JwxtTrainingPlanFilter 培养方案筛选参数
type JwxtTrainingPlanFilter struct {
	CourseSystem string `form:"course_system"` // 课程体系
	CourseAttr   string `form:"course_attr"`   // 课程属性 (必修/选修)
	CourseName   string `form:"course_name"`   // 课程名称（模糊搜索）
	Semester     string `form:"semester"`      // 开设学期
}

// JwxtCourseItem 周课表中某一门课
type JwxtCourseItem struct {
	DayOfWeek  int    `json:"day_of_week"` // 星期（1=星期一 ... 7=星期日）
	CourseName string `json:"course_name"` // 课程名称
	ClassRoom  string `json:"class_room"`  // 上课地点
	Section    string `json:"section"`     // 节次（第1,2节 / 第3,4节...）
}

// JwxtCourseScheduleResponse 教务课表返回结构体
type JwxtClassScheduleResponse struct {
	CourseName string `json:"course_name"` // 课程名称
	Teacher    string `json:"teacher"`     // 教师
	Weekday    string `json:"weekday"`     // 星期
	Section    string `json:"section"`     // 节次（第1,2节 / 第3,4节...）
	WeekRange  string `json:"week_range"`  // 周次
	ClassRoom  string `json:"class_room"`  // 教室
}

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

// JwxtTextbookRequest 教材查询请求
type JwxtTextbookRequest struct {
	Xnxqid string `form:"xnxqid"` // 开课学期，如 2025-2026-1
}

// JwxtRankingProofRequest 成绩排名证明查询请求
type JwxtRankingProofRequest struct {
	Dyz string `form:"dyz"` // 打印纸张类型，默认 "0"
}

// JwxtRankingProofResponse 成绩排名证明解析结果
type JwxtRankingProofResponse struct {
	MajorRank  string `json:"major_rank"`  // 专业排名
	MajorTotal string `json:"major_total"` // 专业总人数
	AvgScore   string `json:"avg_score"`   // 平均学分绩
}
