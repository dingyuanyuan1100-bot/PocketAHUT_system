package domain

// JwxtExamScheduleResponse 考试安排 VO
type JwxtExamScheduleResponse struct {
	CourseName string `json:"course_name"` // 课程名称
	Teacher    string `json:"teacher"`     // 授课教师
	ExamTime   string `json:"exam_time"`   // 考试时间
	ExamRoom   string `json:"exam_room"`   // 考场
	SeatNum    string `json:"seat_num"`    // 座位号
}

// ExamScheduleType 考试安排类型
// 从 1 开始编码，避免零值为有效值
type ExamScheduleType int

const (
	CExamSchedule ExamScheduleType = iota + 1 // 1-正考安排
	DExamSchedule                             // 2-补考安排
)
