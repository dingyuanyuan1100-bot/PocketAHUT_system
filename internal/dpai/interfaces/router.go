package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册安工小智路由。
func RegisterRoutes(h *Handler) router.Registrant {
	return func(r gin.IRouter) {
		auth := r.Group("/dpai")
		auth.Use(middleware.APIRateLimit(), middleware.Auth())
		{
			auth.GET("/conversation", h.GetConversation)
			auth.POST("/conversation", h.NewConversation)
			auth.GET("/conversation/list", h.GetClientList)
			auth.POST("/v1/chat/completions", h.Chat)
			auth.GET("/conversation/messages", h.GetHistory)
		}
	}
}
