package dorm

import (
	"github.com/domye/campus/internal/di"
	dormIF "github.com/domye/campus/internal/dorm/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (Module) Metadata() di.ModuleMetadata {
	return di.ModuleMetadata{
		ID: "dorm", OwnerPath: "internal/dorm",
		Access:     []di.AccessScope{di.AccessPublic, di.AccessAuthenticated},
		DataScopes: []di.DataScope{di.DataPublic, di.DataUserBound, di.DataCredential},
		Effects:    []di.EffectClass{di.EffectRead, di.EffectLocalMutation, di.EffectUpstreamMutation},
	}
}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{dormIF.Provide(ctx.Services.DormSvc)}
}
