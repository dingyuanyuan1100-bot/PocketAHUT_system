package router

import (
	"github.com/domye/campus/controller"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

// SetElectricityRouter 设置电费系统路由
func SetElectricityRouter(router *gin.Engine) {
	// 公开接口（不需要认证）
	electricityPublic := router.Group("/electricity")
	electricityPublic.Use(middleware.PublicRateLimiter.Middleware())
	{
		// 获取楼栋列表
		electricityPublic.GET("/buildings", controller.GetDormBuildingList)
	}

	// 需要认证的接口
	electricity := router.Group("/electricity")
	electricity.Use(middleware.APIRateLimiter.Middleware(), middleware.Auth())
	{
		// 查询电费余额
		electricity.GET("/balance", controller.GetElectricityBalance)
	}
}
