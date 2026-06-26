package router

import (
	"github.com/domye/campus/controller"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

func SetCafeteriaRouter(router *gin.Engine, h *controller.CafeteriaHandler) {
	// 客户 API（公开数据）
	customer := router.Group("/cafeteria")
	customer.GET("/dishes", h.ListDishesCustomer)
	customer.GET("/compare", h.Compare)
	customer.GET("/categories", h.ListCategoriesCustomer)
	customer.GET("/windows", h.ListWindowsCustomer)

	// 管理 API
	admin := router.Group("/admin")
	admin.Use(middleware.AdminAuth())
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
	admin.POST("/dish/batch", h.BatchCreateDishes)
	admin.PUT("/dish/:id", h.UpdateDish)
	admin.DELETE("/dish/:id", h.DeleteDish)
	admin.GET("/synonym", h.ListSynonyms)
	admin.POST("/synonym", h.CreateSynonym)
	admin.PUT("/synonym/:id", h.UpdateSynonym)
	admin.DELETE("/synonym/:id", h.DeleteSynonym)
}
