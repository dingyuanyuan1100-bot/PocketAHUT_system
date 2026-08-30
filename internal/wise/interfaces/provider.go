package interfaces

import (
	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/wise/application"
	"github.com/domye/campus/router"
)

// Provide 注册 88wise 模块路由
func Provide(cf *client.ClientFactory, credResolver *credential.Resolver) router.Registrant {
	return RegisterRoutes(NewHandler(application.NewService(cf.NewWiseClient(), credResolver)))
}
