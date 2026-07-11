package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册食堂管理相关路由
func RegisterRoutes(h *Handler) router.Registrant {
	return func(r gin.IRouter) {
		// 管理 API（AdminAuth）
		admin := r.Group("/admin")
		admin.Use(middleware.AdminAuth())
		{
			admin.GET("/window", h.ListWindows)
			admin.POST("/window", h.CreateWindow)
			admin.PUT("/window/:id", h.UpdateWindow)
			admin.DELETE("/window/:id", h.DeleteWindow)

			admin.GET("/dish-category", h.ListCategories)
			admin.POST("/dish-category", h.CreateCategory)
			admin.PUT("/dish-category/:id", h.UpdateCategory)
			admin.DELETE("/dish-category/:id", h.DeleteCategory)

			admin.GET("/dish", h.ListDishes)
			admin.POST("/dish", h.CreateDish)
			admin.PUT("/dish/:id", h.UpdateDish)
			admin.DELETE("/dish/:id", h.DeleteDish)
			admin.POST("/dish/batch", h.BatchCreateDishes)
		}

		// 公开 API
		r.GET("/canteen/compare", middleware.APIRateLimit(), h.Compare)
	}
}
