package router

import (
	"github.com/domye/campus/controller"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

func SetNotificationRouter(router *gin.Engine, h *controller.NotificationHandler) {
	// 客户 API（公开）
	customer := router.Group("/notification")
	customer.Use(middleware.APIRateLimiter.Middleware())
	{
		customer.GET("/latest", h.GetLatest)
	}

	// 管理 API（AdminAuth）
	admin := router.Group("/admin")
	admin.Use(middleware.AdminAuth())
	{
		admin.GET("/notification", h.List)
		admin.POST("/notification", h.Create)
		admin.PUT("/notification/:id", h.Update)
		admin.DELETE("/notification/:id", h.Delete)
	}
}
