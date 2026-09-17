package dorm

import (
	"github.com/domye/campus/internal/di"
	dormIF "github.com/domye/campus/internal/dorm/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{dormIF.RegisterRoutes(dormIF.NewHandler(ctx.Services.DormSvc))}
}
