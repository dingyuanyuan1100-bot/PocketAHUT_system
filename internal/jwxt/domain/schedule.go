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

// JwxtExamScheduleResponse 考试安排 VO
type JwxtExamScheduleResponse struct {
	CourseName string `json:"course_name"` // 课程名称
	Teacher    string `json:"teacher"`     // 授课教师
	ExamTime   string `json:"exam_time"`   // 考试时间
	ExamRoom   string `json:"exam_room"`   // 考场
	SeatNum    string `json:"seat_num"`    // 座位号
}

// JwxtClassScheduleQueryRequest 班级课表查询请求
// 通过教务系统 kbcx/kbxx_xzb_ifr 接口查询指定班级的课表。
type JwxtClassScheduleQueryRequest struct {
	Semester    string `json:"semester" form:"semester"`       // 学年学期，如 2024-2025-1
	Department  string `json:"department" form:"department"`   // 上课院系编码，如 10
	Grade       string `json:"grade" form:"grade"`             // 上课年级，如 2024
	Major       string `json:"major" form:"major"`             // 上课专业编码，如 1004
	ClassName   string `json:"class_name" form:"class_name"`   // 班级名称，如 242
	WeekFrom    string `json:"week_from" form:"week_from"`     // 起始周次（空=不限）
	WeekTo      string `json:"week_to" form:"week_to"`         // 结束周次（空=不限）
	WeekdayFrom string `json:"weekday_from" form:"weekday_from"` // 起始星期（1=一, 7=日）
	WeekdayTo   string `json:"weekday_to" form:"weekday_to"`     // 结束星期
	SectionFrom string `json:"section_from" form:"section_from"` // 起始节次（01-12）
	SectionTo   string `json:"section_to" form:"section_to"`     // 结束节次
}

// DefaultKbjcmsID 教务系统默认节次模式 ID（常量，业务层共用）
const DefaultKbjcmsID = "9697EC28830EB8C8E0531583640A461C"

// JwxtScheduleFilter 公共课表查询筛选参数
// 教师课表、教室课表、课程课表均共享此结构。
type JwxtScheduleFilter struct {
	Semester    string `json:"semester" form:"semester"`       // 学年学期
	Department  string `json:"department" form:"department"`   // 上课院系编码
	WeekFrom    string `json:"week_from" form:"week_from"`     // 起始周次
	WeekTo      string `json:"week_to" form:"week_to"`         // 结束周次
	WeekdayFrom string `json:"weekday_from" form:"weekday_from"` // 起始星期（1-7）
	WeekdayTo   string `json:"weekday_to" form:"weekday_to"`     // 结束星期
	SectionFrom string `json:"section_from" form:"section_from"` // 起始节次（01-12）
	SectionTo   string `json:"section_to" form:"section_to"`     // 结束节次
}

// toPostParams 将公共字段转换为教务系统 POST 参数。
func (f JwxtScheduleFilter) ToPostParams() map[string]string {
	m := map[string]string{
		"xnxqh":    f.Semester,
		"kbjcmsid": DefaultKbjcmsID,
		"skyx":      f.Department,
		"zc1":       f.WeekFrom,
		"zc2":       f.WeekTo,
		"skxq1":     f.WeekdayFrom,
		"skxq2":     f.WeekdayTo,
		"jc1":       f.SectionFrom,
		"jc2":       f.SectionTo,
	}
	return m
}

// JwxtTeacherScheduleQueryRequest 教师课表查询请求
// POST kbcx/kbxx_teacher_ifr
type JwxtTeacherScheduleQueryRequest struct {
	JwxtScheduleFilter
	TeacherTitle string `json:"teacher_title" form:"teacher_title"` // 教师职称编码
	TeacherID    string `json:"teacher_id" form:"teacher_id"`       // 教师ID（hidden）
	TeacherName  string `json:"teacher_name" form:"teacher_name"`   // 教师姓名
}

// ToPostParams 合并公共字段与教师特有字段。
func (r JwxtTeacherScheduleQueryRequest) ToPostParams() map[string]string {
	m := r.JwxtScheduleFilter.ToPostParams()
	m["jszc"] = r.TeacherTitle
	m["skjsid"] = r.TeacherID
	m["skjs"] = r.TeacherName
	return m
}

// JwxtClassroomScheduleQueryRequest 教室课表查询请求
// POST kbcx/kbxx_classroom_ifr
type JwxtClassroomScheduleQueryRequest struct {
	JwxtScheduleFilter
	CampusID string `json:"campus_id" form:"campus_id"` // 校区ID
	BuildingID string `json:"building_id" form:"building_id"` // 教学楼ID
	TeacherID string `json:"teacher_id" form:"teacher_id"`   // 教师ID（hidden）
	TeacherName string `json:"teacher_name" form:"teacher_name"` // 教师姓名
}

// ToPostParams 合并公共字段与教室特有字段。
func (r JwxtClassroomScheduleQueryRequest) ToPostParams() map[string]string {
	m := r.JwxtScheduleFilter.ToPostParams()
	m["xqid"] = r.CampusID
	m["jzwid"] = r.BuildingID
	m["skjsid"] = r.TeacherID
	m["skjs"] = r.TeacherName
	return m
}

// JwxtCourseScheduleQueryRequest 课程课表查询请求
// POST kbcx/kbxx_kc_ifr
type JwxtCourseScheduleQueryRequest struct {
	JwxtScheduleFilter
	CourseDept string `json:"course_dept" form:"course_dept"` // 开课院系编码
	CourseMajor string `json:"course_major" form:"course_major"` // 授课院系编码
	CourseNature string `json:"course_nature" form:"course_nature"` // 课程性质（必修/限选/任选/公选）
	CourseID string `json:"course_id" form:"course_id"`       // 课程ID（hidden）
	CourseName string `json:"course_name" form:"course_name"` // 课程名称
}

// ToPostParams 合并公共字段与课程特有字段。
func (r JwxtCourseScheduleQueryRequest) ToPostParams() map[string]string {
	m := r.JwxtScheduleFilter.ToPostParams()
	m["skyx"] = r.CourseDept
	m["kkyx"] = r.CourseMajor
	m["zzdKcSX"] = r.CourseNature
	m["kcid"] = r.CourseID
	m["kcmc"] = r.CourseName
	return m
}

// JwxtScheduleTableItem 实体课表（班级/教师/教室/课程）单条记录
// 源自 kbcx/kbxx_*_ifr 的“实体 × 节次”网格。
type JwxtScheduleTableItem struct {
	EntityName string `json:"entity_name"` // 行表头实体名（班级名/教师名/教室名/课程名）
	CourseName string `json:"course_name"` // 课程名称
	Teacher    string `json:"teacher"`     // 教师
	Weekday    string `json:"weekday"`     // 星期
	Section    string `json:"section"`     // 节次（第1,2节 / 第3,4节...）
	WeekRange  string `json:"week_range"`  // 周次
	ClassRoom  string `json:"class_room"`  // 教室
	ClassNames string `json:"class_names"` // 上课班级列表（教室课表特有，可空）
}

// ExamScheduleType 考试安排类型
// 从 1 开始编码，避免零值为有效值
type ExamScheduleType int

const (
	CExamSchedule ExamScheduleType = iota + 1 // 1-正考安排
	DExamSchedule                             // 2-补考安排
)
