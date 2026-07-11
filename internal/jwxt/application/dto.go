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

// JwxtWeeklyScheduleRequest 按日期查询周课表请求
type JwxtWeeklyScheduleRequest struct {
	Rq string `form:"rq"`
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

// JwxtRankingProofRequest 成绩排名证明查询请求
type JwxtRankingProofRequest struct {
	Dyz string `form:"dyz"` // 打印纸张类型，默认 "0"
}

// ---------- 对外暴露别名 ----------
// （方便 interfaces 层引用领域类型，无需跨层 import domain）

type (
	JwxtBindResponse         = domain.JwxtBindResponse
	JwxtBindStatus           = domain.JwxtBindStatus
	JwxtGradeResponse        = domain.JwxtGradeResponse
	JwxtGradeDetailResponse  = domain.JwxtGradeDetailResponse
	JwxtExamScheduleResponse = domain.JwxtExamScheduleResponse
	JwxtClassScheduleResponse = domain.JwxtClassScheduleResponse
	JwxtCourseItem           = domain.JwxtCourseItem
	JwxtTrainingPlanItem     = domain.JwxtTrainingPlanItem
	JwxtTextbookItem         = domain.JwxtTextbookItem
	JwxtRankingProofResponse = domain.JwxtRankingProofResponse
)
