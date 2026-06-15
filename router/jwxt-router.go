package router

import (
	"github.com/domye/campus/controller"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

func SetJwxtRouter(router *gin.Engine) {
	jwxtRouter := router.Group("/jwxt")
	jwxtRouter.Use(middleware.APIRateLimiter.Middleware(), middleware.Auth()) // 需要 JWT 认证
	{

		jwxtRouter.GET("/grades", controller.GetJwxtGrades)          // 查询成绩
		jwxtRouter.GET("/exam", controller.GetJwxtExamSchedule)      // 查询考试安排
		jwxtRouter.GET("/course", controller.GetJwxtClassSchedule)   // 查询课程表（整学期）
		jwxtRouter.GET("/weekly", controller.GetJwxtWeeklySchedule)  // 按日期查询周课表
		jwxtRouter.GET("/daily", controller.GetJwxtDailySchedule)    // 按日期查询当日课表

	}
}
