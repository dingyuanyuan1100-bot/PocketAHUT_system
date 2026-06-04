package router

import (
	"github.com/domye/campus/controller"
	"github.com/gin-gonic/gin"
)

func SetUserRouter(router *gin.Engine) {
	// 一级用户路由组
	userGroup := router.Group("/user")
	{
		// 基础接口
		userGroup.GET("/login", controller.Login)
		userGroup.GET("/logout", controller.Logout)
		userGroup.GET("/info", controller.GetUserInfo)

		// 系统绑定相关
		sysGroup := userGroup.Group("/sys")
		{
			sysGroup.GET("/bind", controller.SysBind)
			sysGroup.GET("/list", controller.SysList)
			sysGroup.GET("/status", controller.SysStatus)
			sysGroup.GET("/unbind", controller.SysUnbind)
		}
	}
}
