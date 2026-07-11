package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册定时任务路由
func RegisterRoutes(h *Handler) router.Registrant {
	return func(r gin.IRouter) {
		// 需要认证的接口
		// 用户配置接口（需登录）
		task := r.Group("/user/tasks")
		task.Use(middleware.APIRateLimit(), middleware.Auth())
		{
			task.GET("", h.ListTasks)
			task.PUT("/electricity", h.UpsertElectricityTask)
			task.PUT("/grade", h.UpsertGradeTask)
			task.DELETE("/:taskType", h.DeleteTask)
		}

		// 测试接口（需管理员密钥）
		test := r.Group("/admin/tasks")
		test.Use(middleware.APIRateLimit(), middleware.AdminAuth())
		{
			test.POST("/test/:taskType/:userId", h.TestExecuteTask)
		}
	}
}
