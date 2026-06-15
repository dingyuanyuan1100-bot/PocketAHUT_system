package router

import (
	"github.com/domye/campus/controller"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

func SetLaundryRouter(router *gin.Engine) {
	// 按用户宿舍查询洗衣机状态（需认证）
	router.GET("/laundry", middleware.APIRateLimiter.Middleware(), middleware.Auth(), controller.GetLaundryStatusByUser)

	// 按 positionId 查询所有设备（调试用）
	router.GET("/laundry/detail", middleware.PublicRateLimiter.Middleware(), controller.GetLaundryDetail)
}
