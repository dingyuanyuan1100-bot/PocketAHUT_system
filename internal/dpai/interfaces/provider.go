package interfaces

import (
	dpaiApp "github.com/domye/campus/internal/dpai/application"
	"github.com/domye/campus/router"
)

// Provide 注册安工小智模块路由（service 的构造属于模块根 di.go）。
func Provide(svc *dpaiApp.Service) router.Registrant {
	return RegisterRoutes(NewHandler(svc))
}
