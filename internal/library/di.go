package library

import (
	"github.com/domye/campus/internal/di"
	libIF "github.com/domye/campus/internal/library/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{libIF.Provide(ctx.ClientFactory)}
}

func init() {
	di.Register(Module{})
}
