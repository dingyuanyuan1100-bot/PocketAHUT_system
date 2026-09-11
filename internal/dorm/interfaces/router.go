package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册宿舍相关路由
func RegisterRoutes(h *Handler) router.Registrant {
	return func(r gin.IRouter) {
		// 公开接口（无需登录）
		public := r.Group("/dorm")
		public.Use(middleware.PublicRateLimit())
		{
			public.GET("/buildings", h.GetBuildings)
		}

		// 需登录
		dormRouter := r.Group("/dorm")
		dormRouter.Use(middleware.APIRateLimit(), middleware.Auth())
		{
			// 宿舍绑定（电费查询）
			dormRouter.POST("/bind", h.BindDormRoom)
			dormRouter.GET("/binding", h.GetDormBinding)
			dormRouter.DELETE("/binding", h.DeleteDormBinding)

			// 晚寝签到
			dormRouter.GET("/task", h.GetDormTaskInfo)
			dormRouter.GET("/sign-status", h.GetDormSignStatus)
			dormRouter.GET("/sign-records", h.GetDormSignRecords)
			dormRouter.POST("/sign", h.DoDormSign)
		}
	}
}
