package network

import (
	"github.com/domye/campus/internal/di"
	networkIF "github.com/domye/campus/internal/network/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (Module) Metadata() di.ModuleMetadata {
	return di.ModuleMetadata{
		ID: "network", OwnerPath: "internal/network",
		Access:     []di.AccessScope{di.AccessAuthenticated},
		DataScopes: []di.DataScope{di.DataUserBound, di.DataCredential},
		Effects:    []di.EffectClass{di.EffectRead, di.EffectUpstreamMutation},
	}
}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{networkIF.Provide(ctx.Services.NetworkSvc)}
}
