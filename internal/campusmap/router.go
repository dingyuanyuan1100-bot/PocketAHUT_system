package campusmap

import (
	"net/http"
	"strings"

	"github.com/domye/campus/config"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
	campusmapDB "github.com/domye/campus/storage/database/campusmap"
	"github.com/gin-gonic/gin"
)

func Provide(cfg *config.Config, repo *campusmapDB.Repo) router.Registrant {
	campusCfg := cfg.CampusMap
	return RegisterRoutes(NewHandler(NewService(campusCfg, repo)), campusCfg)
}

func RegisterRoutes(h *Handler, cfg config.CampusMapConfig) router.Registrant {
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
		if dir, publicBase := cfg.UploadDir, cfg.PublicBaseURL; dir != "" && strings.HasPrefix(publicBase, "/") {
			r.StaticFS(publicBase, http.Dir(dir))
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
			admin.POST("/uploads", h.Upload)

		}
	}
}
