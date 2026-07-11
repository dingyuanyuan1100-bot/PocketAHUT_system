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
			grp.GET("/grades", h.GetJwxtGrades)             // 查询成绩
			grp.GET("/grades/detail", h.GetJwxtGradeDetail) // 查询成绩明细
			grp.GET("/exam", h.GetJwxtExamSchedule)         // 查询考试安排
			grp.GET("/course", h.GetJwxtClassSchedule)      // 查询课程表（整学期）
			grp.GET("/training-plan", h.GetJwxtTrainingPlan) // 查询培养方案
			grp.GET("/textbooks", h.GetJwxtTextbooks)       // 查询教材
			grp.GET("/ranking", h.GetJwxtRankingProof)      // 查询成绩排名证明
		}
	}
}
