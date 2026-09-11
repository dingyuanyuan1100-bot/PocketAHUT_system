package interfaces

import (
	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/vpncas/cas"
	wiseApp "github.com/domye/campus/internal/wise/application"
	"github.com/domye/campus/router"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
	wiseCache "github.com/domye/campus/storage/redis/wise"
)

// Provide 注册 88wise 模块路由
func Provide(cf *client.ClientFactory, casClient *cas.CasClient, credResolver *credential.Resolver, sessionCache wiseCache.SessionCacheRepoInterface, sysCredRepo extSysUserCache.SysCredentialRepoInterface) router.Registrant {
	svc := wiseApp.NewService(cf.NewWiseClient(), sessionCache, sysCredRepo, casClient, credResolver)
	return RegisterRoutes(NewHandler(svc))
}
