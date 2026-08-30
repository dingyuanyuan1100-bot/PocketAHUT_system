package interfaces

import (
	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/credential"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	wiseApp "github.com/domye/campus/internal/wise/application"
	"github.com/domye/campus/router"
	wiseCache "github.com/domye/campus/storage/redis/wise"
)

// Provide 注册 88wise 模块路由
func Provide(cf *client.ClientFactory, vpnCasSvc *vpncasApp.Service, credResolver *credential.Resolver, sessionCache wiseCache.SessionCacheRepoInterface) router.Registrant {
	return RegisterRoutes(NewHandler(wiseApp.NewService(cf.NewWiseClient(), vpnCasSvc, credResolver, sessionCache)))
}
