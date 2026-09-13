package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册教务系统路由
func RegisterRoutes(h *Handler) router.Registrant {
	return func(r gin.IRouter) {
		grp := r.Group("/jwxt")
		grp.Use(middleware.APIRateLimit(), middleware.Auth()) // 需要 JWT 认证
		{
			grp.GET("/grades", h.GetJwxtGrades)                             // 查询成绩
			grp.GET("/grades/detail", h.GetJwxtGradeDetail)                 // 查询成绩明细
			grp.GET("/exam", h.GetJwxtExamSchedule)                         // 查询考试安排
			grp.GET("/course", h.GetJwxtMySchedule)                         // 查询我的课表（整学期）
			grp.GET("/class-schedule", h.GetJwxtClassScheduleQuery)         // 查询班级课表
			grp.GET("/teacher-schedule", h.GetJwxtTeacherScheduleQuery)     // 查询教师课表
			grp.GET("/classroom-schedule", h.GetJwxtClassroomScheduleQuery) // 查询教室课表
			grp.GET("/course-schedule", h.GetJwxtCourseScheduleQuery)       // 查询课程课表
			grp.GET("/idle-classroom", h.GetJwxtIdleClassroom)              // 查询空教室（教室课表）
			grp.GET("/training-plan", h.GetJwxtTrainingPlan)                // 查询培养方案
			grp.GET("/textbooks", h.GetJwxtTextbooks)                       // 查询教材
			grp.GET("/ranking", h.GetJwxtRankingProof)                      // 查询成绩排名证明
		}

		// jwxtapp 路由（智慧教务 H5 JSON 通道）
		appGrp := grp.Group("/app")
		{
			appGrp.GET("/grades", h.GetJwxtAppGrades)                // 查询学期成绩
			appGrp.GET("/course", h.GetJwxtAppSchedule)              // 查询课表
			appGrp.GET("/idle-classroom", h.GetJwxtAppIdleClassroom) // 查询空教室
		}
	}
}
