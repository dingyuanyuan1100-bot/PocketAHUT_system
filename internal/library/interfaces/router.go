package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册图书馆路由
func RegisterRoutes(h *Handler) router.Registrant {
	return func(r gin.IRouter) {
		grp := r.Group("/library")
		grp.Use(middleware.APIRateLimit())
		{
			grp.GET("/search", h.SearchBooks)
			grp.GET("/detail", h.GetBookDetail)
		}
	}
}
