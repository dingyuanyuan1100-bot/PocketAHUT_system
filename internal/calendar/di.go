package calendar

import (
	"github.com/domye/campus/internal/di"
	calendarIF "github.com/domye/campus/internal/calendar/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{calendarIF.Provide(ctx.Repos.Calendar)}
}

func init() {
	di.Register(Module{})
}
