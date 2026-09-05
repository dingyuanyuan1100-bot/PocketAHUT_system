package canteen

import (
	canteenIF "github.com/domye/campus/internal/canteen/interfaces"
	"github.com/domye/campus/internal/di"
	"github.com/domye/campus/router"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{
		canteenIF.Provide(
			ctx.Repos.Canteen,
			ctx.Repos.CanteenCache,
			ctx.Repos.Comment,
			&ctx.Repos.User,
			ctx.Config.Canteen,
		),
	}
}
