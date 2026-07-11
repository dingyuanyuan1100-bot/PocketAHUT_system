package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册图书馆路由
func RegisterRoutes(router *gin.Engine, h *Handler) {
	r := router.Group("/library")
	r.Use(middleware.APIRateLimit())
	{
		r.GET("/search", h.SearchBooks)
		r.GET("/detail", h.GetBookDetail)
	}
}
