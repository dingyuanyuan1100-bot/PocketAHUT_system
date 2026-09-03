package electricity

import (
	"github.com/domye/campus/internal/di"
	electricityIF "github.com/domye/campus/internal/electricity/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{electricityIF.Provide(ctx.Services.ElectricitySvc)}
}

func init() {
	di.Register(Module{})
}
