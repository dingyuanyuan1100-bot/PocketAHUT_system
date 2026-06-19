package router

import (
	"github.com/domye/campus/controller"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

func SetClassroomRouter(router *gin.Engine, h *controller.ClassroomHandler) {
	classroomRouter := router.Group("/classroom")
	classroomRouter.Use(middleware.APIRateLimiter.Middleware(), middleware.Auth()) // 需要 JWT 认证
	{
		classroomRouter.GET("/free", h.GetFreeClassrooms) // 查询空教室
	}
}
