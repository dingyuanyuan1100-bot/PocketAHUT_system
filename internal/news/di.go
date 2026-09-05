package news

import (
	"github.com/domye/campus/internal/di"
	"github.com/domye/campus/internal/news/application"
	newsIF "github.com/domye/campus/internal/news/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (Module) Metadata() di.ModuleMetadata {
	return di.ModuleMetadata{
		ID: "news", OwnerPath: "internal/news",
		Access:     []di.AccessScope{di.AccessPublic, di.AccessAuthenticated},
		DataScopes: []di.DataScope{di.DataPublic, di.DataUserBound},
		Effects:    []di.EffectClass{di.EffectRead, di.EffectLocalMutation},
	}
}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	svc := application.NewService(ctx.Repos.NewsCache, ctx.ClientFactory.NewNewsClient(), ctx.Services.VpnCasSvc)
	return []router.Registrant{newsIF.Provide(ctx.Services.VpnCasSvc, svc)}
}
