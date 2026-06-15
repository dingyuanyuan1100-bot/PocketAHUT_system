package router

import (
	"github.com/domye/campus/controller"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

func SetDormRouter(router *gin.Engine) {
	dormRouter := router.Group("/dorm")
	dormRouter.Use(middleware.APIRateLimiter.Middleware(), middleware.Auth()) // 需要 JWT 认证
	{
		// 宿舍绑定（电费查询）
		dormRouter.POST("/bind", controller.BindDormRoom)
		dormRouter.GET("/binding", controller.GetDormBinding)
		dormRouter.DELETE("/binding", controller.DeleteDormBinding)

		// 晚寝签到
		dormRouter.GET("/task", controller.GetDormTaskInfo)
		dormRouter.POST("/sign", controller.DoDormSign)
	}
}
