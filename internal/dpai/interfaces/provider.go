package interfaces

import (
	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/client"
	dpaiApp "github.com/domye/campus/internal/dpai/application"
	"github.com/domye/campus/router"
	dpaiCache "github.com/domye/campus/storage/redis/dpai"
)

// Provide 注册安工小智模块路由。
func Provide(cf *client.ClientFactory, sessions dpaiCache.SessionRepoInterface, cfg config.DpaiConfig) router.Registrant {
	svc := dpaiApp.NewService(cf.NewDpaiClient(cfg.BaseURL, cfg.AccessToken, cfg.AppID), sessions, cfg.SystemPrompt)
	return RegisterRoutes(NewHandler(svc))
}
