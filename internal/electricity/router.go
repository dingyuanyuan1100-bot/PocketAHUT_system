package electricity

import (
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册电费路由
func RegisterRoutes(router *gin.Engine, h *Handler) {
	public := router.Group("/electricity")
	public.Use(middleware.PublicRateLimit())
	{
		public.GET("/buildings", h.GetDormBuildingList)
	}

	auth := router.Group("/electricity")
	auth.Use(middleware.APIRateLimit(), middleware.Auth())
	{
		auth.GET("/balance", h.GetBalance)
	}
}
