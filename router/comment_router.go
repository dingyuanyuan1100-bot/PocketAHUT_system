package router

import (
	"github.com/domye/campus/controller"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

func SetCommentRouter(router *gin.Engine, h *controller.CommentHandler) {
	if h == nil {
		return
	}

	// 客户 API
	customer := router.Group("/canteen")
	customer.GET("/window/:id/comments", h.List)
	customer.POST("/window/:id/comments", middleware.Auth(), h.Create)
	customer.DELETE("/window/:id/comments/:commentId", middleware.Auth(), h.Delete)
	customer.GET("/comments/random", h.Random)

	// 管理 API
	admin := router.Group("/admin")
	admin.Use(middleware.AdminAuth())
	admin.GET("/comments", h.AdminList)
	admin.DELETE("/window/:id/comments/:commentId", h.AdminDelete)
	admin.POST("/window/:id/comments/:commentId/approve", h.AdminApprove)
}
