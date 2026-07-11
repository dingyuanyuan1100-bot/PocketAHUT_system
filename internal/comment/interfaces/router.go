package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册评论路由
func RegisterRoutes(router *gin.Engine, h *Handler) {
	if h == nil {
		return
	}

	customer := router.Group("/canteen")
	customer.GET("/window/:id/comments", h.List)
	customer.POST("/window/:id/comments", middleware.Auth(), h.Create)
	customer.DELETE("/window/:id/comments/:commentId", middleware.Auth(), h.Delete)
	customer.GET("/comments/random", h.Random)

	admin := router.Group("/admin")
	admin.Use(middleware.AdminAuth())
	admin.GET("/comments", h.AdminList)
	admin.DELETE("/window/:id/comments/:commentId", h.AdminDelete)
	admin.POST("/window/:id/comments/:commentId/approve", h.AdminApprove)
}
