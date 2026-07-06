package router

import (
	"github.com/domye/campus/controller"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
)

// SetTaskRouter 设置定时任务路由
func SetTaskRouter(router *gin.Engine, h *controller.TaskHandler) {
	// 需要认证的接口
	// 用户配置接口（需登录）
	task := router.Group("/user/tasks")
	task.Use(middleware.APIRateLimiter.Middleware(), middleware.Auth())
	{
		task.GET("", h.ListTasks)
		task.PUT("/electricity", h.UpsertElectricityTask)
		task.PUT("/grade", h.UpsertGradeTask)
		task.DELETE("/:taskType", h.DeleteTask)
	}

	// 测试接口（需管理员密钥）
	test := router.Group("/admin/tasks")
	test.Use(middleware.APIRateLimiter.Middleware(), middleware.AdminAuth())
	{
		test.POST("/test/:taskType/:userId", h.TestExecuteTask)
	}
}
