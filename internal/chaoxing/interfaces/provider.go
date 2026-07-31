package interfaces

import (
	"github.com/domye/campus/internal/chaoxing/application"
	"github.com/domye/campus/router"
)

// Provide 装配学习通模块，返回路由注册函数。
func Provide(svc *application.Service) router.Registrant {
	return RegisterRoutes(NewHandler(svc))
}
