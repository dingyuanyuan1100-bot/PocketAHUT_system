package chaoxing

import (
	"github.com/domye/campus/internal/di"
	chaoxingIF "github.com/domye/campus/internal/chaoxing/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{chaoxingIF.Provide(ctx.Services.ChaoxingSvc)}
}

func init() {
	di.Register(Module{})
}
