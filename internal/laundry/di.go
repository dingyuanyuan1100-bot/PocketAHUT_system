package laundry

import (
	"github.com/domye/campus/internal/di"
	laundryIF "github.com/domye/campus/internal/laundry/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{laundryIF.Provide(ctx.ClientFactory, ctx.Repos.Dorm)}
}

func init() {
	di.Register(Module{})
}
