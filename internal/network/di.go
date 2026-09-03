package network

import (
	"github.com/domye/campus/internal/di"
	networkIF "github.com/domye/campus/internal/network/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{networkIF.Provide(ctx.Services.NetworkSvc)}
}

func init() {
	di.Register(Module{})
}
