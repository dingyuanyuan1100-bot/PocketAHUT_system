package router

import (
	"github.com/domye/campus/controller"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

func SetJwxtRouter(router *gin.Engine, h *controller.JwxtHandler) {
	jwxtRouter := router.Group("/jwxt")
	jwxtRouter.Use(middleware.APIRateLimit(), middleware.Auth()) // 需要 JWT 认证
	{

		jwxtRouter.GET("/grades", h.GetJwxtGrades)             // 查询成绩
		jwxtRouter.GET("/grades/detail", h.GetJwxtGradeDetail) // 查询成绩明细
		jwxtRouter.GET("/exam", h.GetJwxtExamSchedule)         // 查询考试安排
		jwxtRouter.GET("/course", h.GetJwxtClassSchedule)      // 查询课程表（整学期）
		// jwxtRouter.GET("/weekly", h.GetJwxtWeeklySchedule)  // 按日期查询周课表
		// jwxtRouter.GET("/daily", h.GetJwxtDailySchedule)    // 按日期查询当日课表
		jwxtRouter.GET("/training-plan", h.GetJwxtTrainingPlan) // 查询培养方案
		jwxtRouter.GET("/textbooks", h.GetJwxtTextbooks)        // 查询教材
		jwxtRouter.GET("/ranking", h.GetJwxtRankingProof)      // 查询成绩排名证明

	}
}
