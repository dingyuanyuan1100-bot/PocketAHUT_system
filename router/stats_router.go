package router

import (
	"github.com/domye/campus/controller"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

func SetStatsRouter(router *gin.Engine, handler *controller.StatsHandler) {
	stats := router.Group("/stats")
	stats.Use(middleware.Auth())

	stats.GET("/summary", handler.GetSummary)
	stats.GET("/users", handler.GetUsers)
	stats.GET("/ips", handler.GetIPs)
	stats.GET("/hot-ips", handler.GetHotIPs)
	stats.GET("/login-logs", handler.GetLoginLogs)
	stats.GET("/operation-logs", handler.GetOperationLogs)
}
