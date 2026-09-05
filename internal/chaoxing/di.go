package chaoxing

import (
	chaoxingIF "github.com/domye/campus/internal/chaoxing/interfaces"
	"github.com/domye/campus/internal/di"
	"github.com/domye/campus/router"
)

type Module struct{}

func (Module) Metadata() di.ModuleMetadata {
	return di.ModuleMetadata{
		ID: "chaoxing", OwnerPath: "internal/chaoxing",
		Access:     []di.AccessScope{di.AccessAuthenticated},
		DataScopes: []di.DataScope{di.DataUserBound, di.DataCredential},
		Effects:    []di.EffectClass{di.EffectRead},
	}
}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{chaoxingIF.Provide(ctx.Services.ChaoxingSvc)}
}
