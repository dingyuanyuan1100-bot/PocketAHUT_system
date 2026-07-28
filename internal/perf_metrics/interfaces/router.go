package interfaces

import (
	"github.com/domye/campus/internal/perf_metrics/application"
	"github.com/domye/campus/router"
	"github.com/gin-gonic/gin"
)

// Provide 创建 perf_metrics 模块并返回 Registrant。
// adminAuth 由 DI 层传入（middleware.AdminAuth），避免 perfmetrics interfaces 直接依赖 middleware 包造成循环导入。
// Provide 创建 perf_metrics 模块并返回 Registrant。
// flush loop 由调用方在 main.go 统一启动，此处不再调用 StartFlushLoop。
func Provide(svc *application.Service, adminAuth gin.HandlerFunc) []router.Registrant {
	h := NewHandler(svc)

	return []router.Registrant{
		// 公开 API
		func(r gin.IRouter) {
			r.GET("/api/perf-metrics/summary", h.GetSummary)
			r.GET("/api/perf-metrics/detail", h.GetDetail)
			r.GET("/api/perf-metrics/hourly", h.GetHourlySummary)
		},
		// Admin API（受 AdminAuth 保护）
		func(r gin.IRouter) {
			admin := r.Group("/admin/perf-metrics")
			admin.Use(adminAuth)
			admin.GET("/paths", h.ListPaths)
			admin.POST("/paths", h.CreatePath)
			admin.PUT("/paths/:id", h.UpdatePath)
			admin.DELETE("/paths/:id", h.DeletePath)
		},
	}
}
