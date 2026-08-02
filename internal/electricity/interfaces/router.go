package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册电费路由
func RegisterRoutes(h *Handler) router.Registrant {
	return func(r gin.IRouter) {
		auth := r.Group("/electricity")
		auth.Use(middleware.APIRateLimit(), middleware.Auth())
		{
			auth.GET("/balance", h.GetBalance)
			auth.POST("/charge/orders", h.CreateChargeOrder)
			auth.GET("/charge/orders/:orderNo", h.GetChargeOrderStatus)
			auth.GET("/charge/orders/:orderNo/detail", h.GetChargeOrderDetail)
		}
	}
}
