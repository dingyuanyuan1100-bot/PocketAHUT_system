package wise

import (
	"github.com/domye/campus/internal/di"
	wiseIF "github.com/domye/campus/internal/wise/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (Module) Metadata() di.ModuleMetadata {
	return di.ModuleMetadata{
		ID: "wise", OwnerPath: "internal/wise",
		Access:     []di.AccessScope{di.AccessAuthenticated},
		DataScopes: []di.DataScope{di.DataUserBound, di.DataCredential},
		Effects:    []di.EffectClass{di.EffectRead, di.EffectUpstreamMutation},
	}
}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{
		wiseIF.Provide(
			ctx.ClientFactory,
			ctx.Services.CasClient,
			ctx.Services.CredResolver,
			ctx.Repos.WiseCache,
			ctx.Repos.ExtSysUserCred,
		),
	}
}
