package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册空教室路由
func RegisterRoutes(router *gin.Engine, h *Handler) {
	r := router.Group("/classroom")
	r.Use(middleware.APIRateLimit(), middleware.Auth())
	{
		r.GET("/free", h.GetFreeClassrooms)
	}
}
