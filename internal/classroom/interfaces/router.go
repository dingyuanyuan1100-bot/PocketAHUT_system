package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册空教室路由
func RegisterRoutes(h *Handler) router.Registrant {
	return func(r gin.IRouter) {
		grp := r.Group("/classroom")
		grp.Use(middleware.APIRateLimit(), middleware.Auth())
		{
			grp.GET("/free", h.GetFreeClassrooms)
		}
	}
}
