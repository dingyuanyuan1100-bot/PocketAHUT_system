package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册校历的公开和管理路由
func RegisterRoutes(h *Handler) router.Registrant {
	return func(r gin.IRouter) {
		// 前台公开 API（限流）
		public := r.Group("/calendar")
		public.Use(middleware.PublicRateLimit())
		{
			public.GET("", h.ListPublished)
		}
		// 后台管理 API（需管理员认证）
		admin := r.Group("/admin/calendar")
		admin.Use(middleware.AdminAuth())
		{
			admin.GET("", h.AdminList)
			admin.POST("", h.AdminSave)
			admin.PUT("/:id", h.AdminSave)
			admin.DELETE("/:id", h.AdminDelete)
		}
	}
}
