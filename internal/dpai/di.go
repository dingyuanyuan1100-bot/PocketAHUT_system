package dpai

import (
	"github.com/domye/campus/internal/di"
	dpaiIF "github.com/domye/campus/internal/dpai/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{
		dpaiIF.Provide(ctx.ClientFactory, ctx.Repos.DpaiSession, ctx.Config.Dpai),
	}
}
