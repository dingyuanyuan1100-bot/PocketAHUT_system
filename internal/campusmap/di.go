package campusmap

import (
	campusmapIF "github.com/domye/campus/internal/campusmap/interfaces"
	"github.com/domye/campus/internal/di"
	"github.com/domye/campus/router"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{campusmapIF.Provide(ctx.Repos.CampusMap, ctx.Repos.CampusMapCache)}
}
