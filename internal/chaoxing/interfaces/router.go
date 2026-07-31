package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册学习通路由。
func RegisterRoutes(h *Handler) router.Registrant {
	return func(r gin.IRouter) {
		grp := r.Group("/api/chaoxing")
		grp.Use(middleware.APIRateLimit(), middleware.Auth())
		{
			grp.GET("/courses", h.GetCourses)
			grp.GET("/works", h.GetWorks)
			grp.GET("/unfinished", h.GetUnfinished)
			grp.GET("/course-works", h.GetCourseWorks)
		}
	}
}
