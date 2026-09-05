package status

import (
	"github.com/domye/campus/internal/di"
	statusIF "github.com/domye/campus/internal/status/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (Module) Metadata() di.ModuleMetadata {
	return di.ModuleMetadata{
		ID: "status", OwnerPath: "internal/status",
		Access:     []di.AccessScope{di.AccessAdmin},
		DataScopes: []di.DataScope{di.DataOperational},
		Effects:    []di.EffectClass{di.EffectRead},
	}
}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{statusIF.Provide(ctx.Shutdown, ctx.Repos.Log)}
}
