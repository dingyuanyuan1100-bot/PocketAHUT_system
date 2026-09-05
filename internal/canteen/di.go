package canteen

import (
	canteenIF "github.com/domye/campus/internal/canteen/interfaces"
	"github.com/domye/campus/internal/di"
	"github.com/domye/campus/router"
)

type Module struct{}

func (Module) Metadata() di.ModuleMetadata {
	return di.ModuleMetadata{
		ID: "canteen", OwnerPath: "internal/canteen",
		Access:     []di.AccessScope{di.AccessPublic, di.AccessAuthenticated, di.AccessAdmin},
		DataScopes: []di.DataScope{di.DataPublic, di.DataUserBound, di.DataOperational},
		Effects:    []di.EffectClass{di.EffectRead, di.EffectLocalMutation},
	}
}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{
		canteenIF.Provide(
			ctx.Repos.Canteen,
			ctx.Repos.CanteenCache,
			ctx.Repos.Comment,
			&ctx.Repos.User,
			ctx.Config.Canteen,
		),
	}
}
