package router

import (
	"github.com/domye/campus/controller"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

func SetDormRouter(router *gin.Engine, h *controller.DormHandler) {

	dormRouter := router.Group("/dorm")
	dormRouter.Use(middleware.APIRateLimiter.Middleware(), middleware.Auth()) // 需要 JWT 认证
	{
		// 宿舍绑定（电费查询）
		dormRouter.POST("/bind", controller.BindDormRoom)
		dormRouter.GET("/binding", controller.GetDormBinding)
		dormRouter.DELETE("/binding", controller.DeleteDormBinding)

		// 晚寝签到
		dormRouter.GET("/task", h.GetDormTaskInfo)
		dormRouter.POST("/sign", h.DoDormSign)
	}
}
