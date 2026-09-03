package status

import (
	"github.com/domye/campus/internal/di"
	statusIF "github.com/domye/campus/internal/status/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{statusIF.Provide(ctx.Shutdown, ctx.Repos.Log)}
}

func init() {
	di.Register(Module{})
}
