package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册 88wise 路由
func RegisterRoutes(h *Handler) router.Registrant {
	return func(r gin.IRouter) {
		wise := r.Group("/wise", middleware.APIRateLimit(), middleware.Auth())
		{
			wise.POST("/scan", h.ScanDevice)
			wise.POST("/pay", h.Pay)
			wise.POST("/ctrl", h.CtrlOrderPort)
			wise.GET("/balance", h.Balance)
			wise.GET("/orders", h.TodayOrders)
		}
	}
}
