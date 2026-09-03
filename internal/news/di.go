package news

import (
	"github.com/domye/campus/internal/di"
	"github.com/domye/campus/internal/news/application"
	newsIF "github.com/domye/campus/internal/news/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	svc := application.NewService(ctx.Repos.NewsCache, ctx.ClientFactory.NewNewsClient(), ctx.Services.VpnCasSvc)
	return []router.Registrant{newsIF.Provide(ctx.Services.VpnCasSvc, svc)}
}

func init() {
	di.Register(Module{})
}
