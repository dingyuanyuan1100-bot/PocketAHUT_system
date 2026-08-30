package interfaces

import (
	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/credential"
	wiseApp "github.com/domye/campus/internal/wise/application"
	"github.com/domye/campus/router"
	wiseCache "github.com/domye/campus/storage/redis/wise"
)

// Provide 注册 88wise 模块路由
func Provide(cf *client.ClientFactory, casClient *client.CasClient, credResolver *credential.Resolver, sessionCache wiseCache.SessionCacheRepoInterface) router.Registrant {
	svc := wiseApp.NewService(cf.NewWiseClient(), sessionCache)
	return RegisterRoutes(NewHandler(svc, casClient, credResolver))
}
