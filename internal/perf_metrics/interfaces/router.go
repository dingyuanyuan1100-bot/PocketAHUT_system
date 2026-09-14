package interfaces

import (
	"github.com/domye/campus/router"
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册性能监控的公开路由与后台管理路由。
func RegisterRoutes(h *Handler, adminAuth gin.HandlerFunc) router.Registrant {
	return func(r gin.IRouter) {
		// 公开 API
		r.GET("/api/perf-metrics/summary", h.GetSummary)
		r.GET("/api/perf-metrics/detail", h.GetDetail)
		r.GET("/api/perf-metrics/hourly", h.GetHourlySummary)

		// Admin API（受 AdminAuth 保护）
		admin := r.Group("/admin/perf-metrics")
		admin.Use(adminAuth)
		admin.GET("/paths", h.ListPaths)
		admin.POST("/paths", h.CreatePath)
		admin.PUT("/paths/:id", h.UpdatePath)
		admin.DELETE("/paths/:id", h.DeletePath)
	}
}
