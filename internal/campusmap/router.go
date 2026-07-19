package campusmap

import (
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
	campusmapDB "github.com/domye/campus/storage/database/campusmap"
	"github.com/gin-gonic/gin"
)

// Provide 组装校园地图模块的依赖并注册路由
func Provide(repo *campusmapDB.Repo) router.Registrant {
	return RegisterRoutes(NewHandler(NewService(repo)))
}

// RegisterRoutes 注册校园地图的公开和管理路由
// 公开 API 使用频率限制中间件，管理 API 使用管理员认证中间件
func RegisterRoutes(h *Handler) router.Registrant {
	return func(r gin.IRouter) {
		// 前台公开 API（限流）
		public := r.Group("/campus-map")
		public.Use(middleware.PublicRateLimit())
		{
			public.GET("/bootstrap", h.Bootstrap)          // 初始化数据
			public.GET("/places", h.ListPlaces)             // 地点列表
			public.GET("/places/:id", h.GetPlace)            // 地点详情
			public.POST("/places/:id/view", h.ViewPlace)    // 增加浏览数
			public.GET("/trending", h.Trending)              // 热门地点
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
