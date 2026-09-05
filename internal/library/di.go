package library

import (
	"github.com/domye/campus/internal/di"
	libIF "github.com/domye/campus/internal/library/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (Module) Metadata() di.ModuleMetadata {
	return di.ModuleMetadata{
		ID: "library", OwnerPath: "internal/library",
		Access:     []di.AccessScope{di.AccessPublic},
		DataScopes: []di.DataScope{di.DataPublic},
		Effects:    []di.EffectClass{di.EffectRead},
	}
}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{libIF.Provide(ctx.ClientFactory)}
}
