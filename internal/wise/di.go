package wise

import (
	"github.com/domye/campus/internal/di"
	wiseIF "github.com/domye/campus/internal/wise/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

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

func init() {
	di.Register(Module{})
}
