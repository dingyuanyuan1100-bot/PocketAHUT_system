package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册洗衣机路由
func RegisterRoutes(h *Handler) router.Registrant {
	return func(r gin.IRouter) {
		r.GET("/laundry", middleware.APIRateLimit(), middleware.Auth(), h.GetStatusByUser)
	}
}
