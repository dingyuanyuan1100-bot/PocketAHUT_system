package interfaces

import (
	"github.com/domye/campus/internal/campusmap/application"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
	campusmapDB "github.com/domye/campus/storage/database/campusmap"
	campusmapCache "github.com/domye/campus/storage/redis/campusmap"
	"github.com/gin-gonic/gin"
)

// Provide 组装校园地图模块的依赖并注册路由
func Provide(dbRepo campusmapDB.RepoInterface, cacheRepo campusmapCache.CacheRepoInterface) router.Registrant {
	return RegisterRoutes(NewHandler(application.NewService(dbRepo, cacheRepo)))
}

// RegisterRoutes 注册校园地图的公开和管理路由
func RegisterRoutes(h *Handler) router.Registrant {
	return func(r gin.IRouter) {
		// 前台公开 API（限流）
		public := r.Group("/campus-map")
		public.Use(middleware.PublicRateLimit())
		{
			public.GET("/bootstrap", h.Bootstrap)
			public.GET("/places", h.ListPlaces)
			public.GET("/places/:id", h.GetPlace)
			public.POST("/places/:id/view", h.ViewPlace)
			public.GET("/trending", h.Trending)
		}
		// 后台管理 API（需管理员认证）
		admin := r.Group("/admin/campus-map")
		admin.Use(middleware.AdminAuth())
		{
			admin.GET("/categories", h.AdminListCategories)
			admin.POST("/categories", h.AdminSaveCategory)
			admin.PUT("/categories/:id", h.AdminSaveCategory)
			admin.DELETE("/categories/:id", h.AdminDeleteCategory)
			admin.GET("/places", h.AdminListPlaces)
			admin.GET("/places/:id", h.AdminGetPlace)
			admin.POST("/places", h.AdminSavePlace)
			admin.PUT("/places/:id", h.AdminSavePlace)
			admin.DELETE("/places/:id", h.AdminDeletePlace)
		}
	}
}
