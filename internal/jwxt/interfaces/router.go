package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册教务系统路由
func RegisterRoutes(router *gin.Engine, h *Handler) {
	r := router.Group("/jwxt")
	r.Use(middleware.APIRateLimit(), middleware.Auth()) // 需要 JWT 认证
	{
		r.GET("/grades", h.GetJwxtGrades)             // 查询成绩
		r.GET("/grades/detail", h.GetJwxtGradeDetail) // 查询成绩明细
		r.GET("/exam", h.GetJwxtExamSchedule)         // 查询考试安排
		r.GET("/course", h.GetJwxtClassSchedule)      // 查询课程表（整学期）
		r.GET("/training-plan", h.GetJwxtTrainingPlan) // 查询培养方案
		r.GET("/textbooks", h.GetJwxtTextbooks)       // 查询教材
		r.GET("/ranking", h.GetJwxtRankingProof)      // 查询成绩排名证明
	}
}
