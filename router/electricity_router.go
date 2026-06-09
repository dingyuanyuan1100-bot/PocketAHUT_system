package router

import (
	"github.com/domye/campus/controller"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

// SetElectricityRouter 设置电费系统路由
func SetElectricityRouter(router *gin.Engine) {
	electricity := router.Group("/electricity")
	electricity.Use(middleware.Auth())
	{
		// 登录
		electricity.POST("/login", controller.ElectricityLogin)

		// 查询电费余额
		electricity.GET("/balance", controller.GetElectricityBalance)
	}
}