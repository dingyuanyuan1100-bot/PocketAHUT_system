package application

import "github.com/domye/campus/internal/jwxt/domain"

// ---------- Command / Query ----------

// JwxtGradeQueryRequest 成绩查询请求
type JwxtGradeQueryRequest struct {
	Semester string `form:"semester"` // 开课学期
	Course   string `form:"course"`   // 课程名称，模糊查询
	Type     string `form:"type"`     // 查询类型：必修、选修
}

// JwxtGradeDetailRequest 成绩明细查询请求
type JwxtGradeDetailRequest struct {
	Jx0404id string `form:"jx0404id"`
	Cj0708id string `form:"cj0708id"`
	Zcj      string `form:"zcj"`
}

// JwxtExamScheduleRequest 考试安排请求
type JwxtExamScheduleRequest struct {
	Semester string `form:"semester"`
}

// JwxtClassScheduleRequest 课表查询请求
type JwxtClassScheduleRequest struct {
	Semester string `form:"semester"`
}

// JwxtTrainingPlanFilter 培养方案筛选参数
type JwxtTrainingPlanFilter struct {
	CourseSystem string `form:"course_system"`
	CourseAttr   string `form:"course_attr"`
	CourseName   string `form:"course_name"`
	Semester     string `form:"semester"`
}

// JwxtTextbookRequest 教材查询请求
type JwxtTextbookRequest struct {
	Xnxqid string `form:"xnxqid"`
}

// JwxtClassScheduleQueryRequest 班级课表查询请求（application 层别名）
type JwxtClassScheduleQueryRequest = domain.JwxtClassScheduleQueryRequest

// JwxtScheduleFilter 公共课表筛选参数（application 层别名）
type JwxtScheduleFilter = domain.JwxtScheduleFilter

// JwxtTeacherScheduleQueryRequest 教师课表查询请求（application 层别名）
type JwxtTeacherScheduleQueryRequest = domain.JwxtTeacherScheduleQueryRequest

// JwxtClassroomScheduleQueryRequest 教室课表查询请求（application 层别名）
type JwxtClassroomScheduleQueryRequest = domain.JwxtClassroomScheduleQueryRequest

// JwxtCourseScheduleQueryRequest 课程课表查询请求（application 层别名）
type JwxtCourseScheduleQueryRequest = domain.JwxtCourseScheduleQueryRequest

// JwxtScheduleTableItem 实体课表单条记录（application 层别名）
type JwxtScheduleTableItem = domain.JwxtScheduleTableItem

// IdleClassroomRequest 空教室查询请求（application 层别名）
type IdleClassroomRequest = domain.IdleClassroomRequest

// IdleClassroomResponse 空教室查询响应（application 层别名）
type IdleClassroomResponse = domain.IdleClassroomResponse

// ---------- 对外暴露别名 ----------
// （方便 interfaces 层引用领域类型，无需跨层 import domain）

type (
	JwxtBindResponse          = domain.JwxtBindResponse
	JwxtBindStatus            = domain.JwxtBindStatus
	JwxtGradeResponse         = domain.JwxtGradeResponse
	JwxtGradeDetailResponse   = domain.JwxtGradeDetailResponse
	JwxtExamScheduleResponse  = domain.JwxtExamScheduleResponse
	JwxtClassScheduleResponse = domain.JwxtClassScheduleResponse
	JwxtCourseItem            = domain.JwxtCourseItem
	JwxtTrainingPlanItem      = domain.JwxtTrainingPlanItem
	JwxtTextbookItem          = domain.JwxtTextbookItem
	JwxtRankingProofResponse  = domain.JwxtRankingProofResponse
)
