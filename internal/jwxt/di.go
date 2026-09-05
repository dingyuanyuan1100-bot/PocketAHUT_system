package jwxt

import (
	"github.com/domye/campus/internal/di"
	jwxtIF "github.com/domye/campus/internal/jwxt/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (Module) Metadata() di.ModuleMetadata {
	return di.ModuleMetadata{
		ID: "jwxt", OwnerPath: "internal/jwxt",
		Access:     []di.AccessScope{di.AccessAuthenticated},
		DataScopes: []di.DataScope{di.DataUserBound, di.DataCredential},
		Effects:    []di.EffectClass{di.EffectRead},
	}
}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{jwxtIF.Provide(ctx.Services.JwxtSvc)}
}
