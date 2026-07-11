package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册电费路由
func RegisterRoutes(h *Handler) router.Registrant {
	return func(r gin.IRouter) {
		public := r.Group("/electricity")
		public.Use(middleware.PublicRateLimit())
		{
			public.GET("/buildings", h.GetDormBuildingList)
		}

		auth := r.Group("/electricity")
		auth.Use(middleware.APIRateLimit(), middleware.Auth())
		{
			auth.GET("/balance", h.GetBalance)
		}
	}
}
