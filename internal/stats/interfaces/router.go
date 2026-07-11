package interfaces

import (
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册监控统计路由
func RegisterRoutes(h *Handler) router.Registrant {
	return func(r gin.IRouter) {
		admin := r.Group("/admin")
		admin.Use(middleware.AdminAuth())

		admin.GET("/stats/summary", h.GetSummary)
		admin.GET("/stats/login-logs", h.GetLoginLogs)
		admin.GET("/stats/operation-logs", h.GetOperationLogs)
	}
}
