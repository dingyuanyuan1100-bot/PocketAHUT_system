package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册食堂管理相关路由
func RegisterRoutes(h *Handler, ch *CommentHandler) router.Registrant {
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

			// 评论管理
			admin.GET("/comments", ch.AdminListComments)
			admin.DELETE("/window/:id/comments/:commentId", ch.AdminDeleteComment)
			admin.POST("/window/:id/comments/:commentId/approve", ch.AdminApproveComment)
		}

		// 公开 API（客户端查询）
		r.GET("/canteen/dishes", middleware.APIRateLimit(), h.ListDishes)
		r.GET("/canteen/windows", middleware.APIRateLimit(), h.ListWindows)
		r.GET("/canteen/categories", middleware.APIRateLimit(), h.ListCategories)
		r.GET("/canteen/compare", middleware.APIRateLimit(), h.Compare)

		// 评论（客户端）
		customer := r.Group("/canteen")
		customer.GET("/window/:id/comments", ch.ListComments)
		customer.POST("/window/:id/comments", middleware.Auth(), ch.CreateComment)
		customer.DELETE("/window/:id/comments/:commentId", middleware.Auth(), ch.DeleteComment)
		customer.GET("/comments/random", ch.RandomComments)
	}
}
