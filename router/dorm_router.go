package router

import (
	"github.com/domye/campus/controller"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

func SetDormRouter(router *gin.Engine) {
	dormRouter := router.Group("/dorm")
	dormRouter.Use(middleware.Auth()) // 需要 JWT 认证
	{
		dormRouter.GET("/task", controller.GetDormTaskInfo)
		dormRouter.POST("/sign", controller.DoDormSign)
	}
}
