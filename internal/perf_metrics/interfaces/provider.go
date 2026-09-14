package interfaces

import (
	"github.com/domye/campus/internal/perf_metrics/application"
	"github.com/domye/campus/router"
	"github.com/gin-gonic/gin"
)

// Provide 组装性能监控模块并返回 Registrant。
// adminAuth 由 DI 层传入（middleware.AdminAuth），避免 interfaces 直接依赖 middleware 包造成循环导入。
// flush loop 由调用方在 main.go 统一启动。
func Provide(svc *application.Service, adminAuth gin.HandlerFunc) router.Registrant {
	return RegisterRoutes(NewHandler(svc), adminAuth)
}
