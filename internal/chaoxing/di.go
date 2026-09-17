package chaoxing

import (
	chaoxingIF "github.com/domye/campus/internal/chaoxing/interfaces"
	"github.com/domye/campus/internal/di"
	"github.com/domye/campus/router"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{chaoxingIF.RegisterRoutes(chaoxingIF.NewHandler(ctx.Services.ChaoxingSvc))}
}
