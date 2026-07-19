package campusmap

import (
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
	campusmapDB "github.com/domye/campus/storage/database/campusmap"
	"github.com/gin-gonic/gin"
)

func Provide(repo *campusmapDB.Repo) router.Registrant {
	return RegisterRoutes(NewHandler(NewService(repo)))
}

func RegisterRoutes(h *Handler) router.Registrant {
	return func(r gin.IRouter) {
		public := r.Group("/campus-map")
		public.Use(middleware.PublicRateLimit())
		{
			public.GET("/bootstrap", h.Bootstrap)
			public.GET("/places", h.ListPlaces)
			public.GET("/places/:id", h.GetPlace)
			public.POST("/places/:id/view", h.ViewPlace)
			public.GET("/trending", h.Trending)
		}
		admin := r.Group("/admin/campus-map")
		admin.Use(middleware.AdminAuth())
		{
			admin.GET("/campuses", h.AdminListCampuses)
			admin.POST("/campuses", h.AdminSaveCampus)
			admin.PUT("/campuses/:id", h.AdminSaveCampus)
			admin.DELETE("/campuses/:id", h.AdminDeleteCampus)
			admin.GET("/categories", h.AdminListCategories)
			admin.POST("/categories", h.AdminSaveCategory)
			admin.PUT("/categories/:id", h.AdminSaveCategory)
			admin.DELETE("/categories/:id", h.AdminDeleteCategory)
			admin.GET("/places", h.AdminListPlaces)
			admin.GET("/places/:id", h.AdminGetPlace)
			admin.POST("/places", h.AdminSavePlace)
			admin.PUT("/places/:id", h.AdminSavePlace)
			admin.DELETE("/places/:id", h.AdminDeletePlace)
			admin.POST("/places/import", h.AdminImportPlaces)
		}
	}
}
