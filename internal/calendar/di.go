package calendar

import (
	calendarIF "github.com/domye/campus/internal/calendar/interfaces"
	"github.com/domye/campus/internal/di"
	"github.com/domye/campus/router"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{calendarIF.Provide(ctx.Repos.Calendar)}
}
