package jwxt

import (
	"github.com/domye/campus/internal/di"
	jwxtIF "github.com/domye/campus/internal/jwxt/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{jwxtIF.RegisterRoutes(jwxtIF.NewHandler(ctx.Services.JwxtSvc))}
}
