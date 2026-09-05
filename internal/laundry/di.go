package laundry

import (
	"github.com/domye/campus/internal/di"
	laundryIF "github.com/domye/campus/internal/laundry/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (Module) Metadata() di.ModuleMetadata {
	return di.ModuleMetadata{
		ID: "laundry", OwnerPath: "internal/laundry",
		Access:     []di.AccessScope{di.AccessAuthenticated},
		DataScopes: []di.DataScope{di.DataUserBound},
		Effects:    []di.EffectClass{di.EffectRead},
	}
}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{laundryIF.Provide(ctx.ClientFactory, ctx.Repos.Dorm)}
}
