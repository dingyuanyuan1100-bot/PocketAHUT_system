package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册宿舍相关路由
func RegisterRoutes(h *Handler) router.Registrant {
	return func(r gin.IRouter) {
		dormRouter := r.Group("/dorm")
		dormRouter.Use(middleware.APIRateLimit(), middleware.Auth()) // 需要 JWT 认证
		{
			// 宿舍绑定（电费查询）
			dormRouter.POST("/bind", h.BindDormRoom)
			dormRouter.GET("/binding", h.GetDormBinding)
			dormRouter.DELETE("/binding", h.DeleteDormBinding)

			// 晚寝签到
			dormRouter.GET("/task", h.GetDormTaskInfo)
			dormRouter.POST("/sign", h.DoDormSign)
		}
	}
}
