package electricity

import (
	"github.com/domye/campus/internal/di"
	electricityIF "github.com/domye/campus/internal/electricity/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (Module) Metadata() di.ModuleMetadata {
	return di.ModuleMetadata{
		ID: "electricity", OwnerPath: "internal/electricity",
		Access:     []di.AccessScope{di.AccessAuthenticated},
		DataScopes: []di.DataScope{di.DataUserBound},
		Effects:    []di.EffectClass{di.EffectRead, di.EffectUpstreamMutation},
	}
}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{electricityIF.Provide(ctx.Services.ElectricitySvc)}
}
