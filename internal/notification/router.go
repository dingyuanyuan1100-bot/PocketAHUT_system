package notification

import (
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册通知公告路由
func RegisterRoutes(router *gin.Engine, h *Handler) {
	customer := router.Group("/notification")
	customer.Use(middleware.APIRateLimit())
	{
		customer.GET("/latest", h.GetLatest)
	}

	admin := router.Group("/admin")
	admin.Use(middleware.AdminAuth())
	{
		admin.GET("/notification", h.List)
		admin.POST("/notification", h.Create)
		admin.PUT("/notification/:id", h.Update)
		admin.DELETE("/notification/:id", h.Delete)
	}
}
