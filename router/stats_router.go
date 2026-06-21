package router

import (
	"github.com/domye/campus/controller"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

func SetStatsRouter(router *gin.Engine, handler *controller.StatsHandler) {
	admin := router.Group("/admin")
	admin.Use(middleware.AdminAuth())

	admin.GET("/stats/summary", handler.GetSummary)
	admin.GET("/stats/users", handler.GetUsers)
	admin.GET("/stats/ips", handler.GetIPs)
	admin.GET("/stats/hot-ips", handler.GetHotIPs)
	admin.GET("/stats/login-logs", handler.GetLoginLogs)
	admin.GET("/stats/operation-logs", handler.GetOperationLogs)
}
