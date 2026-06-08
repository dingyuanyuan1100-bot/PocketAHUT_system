package router

import (
	"github.com/domye/campus/controller"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

func SetJwxtRouter(router *gin.Engine) {
	jwxtRouter := router.Group("/jwxt")
	jwxtRouter.Use(middleware.Auth()) // 需要 JWT 认证
	{

		jwxtRouter.GET("/grades", controller.GetJwxtGrades)        // 查询成绩
		jwxtRouter.GET("/exam", controller.GetJwxtExamSchedule)    // 查询考试安排
		jwxtRouter.GET("/course", controller.GetJwxtClassSchedule) // 查询考试安排

	}
}
