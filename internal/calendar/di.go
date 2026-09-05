package calendar

import (
	calendarIF "github.com/domye/campus/internal/calendar/interfaces"
	"github.com/domye/campus/internal/di"
	"github.com/domye/campus/router"
)

type Module struct{}

func (Module) Metadata() di.ModuleMetadata {
	return di.ModuleMetadata{
		ID: "calendar", OwnerPath: "internal/calendar",
		Access:     []di.AccessScope{di.AccessPublic, di.AccessAdmin},
		DataScopes: []di.DataScope{di.DataPublic, di.DataOperational},
		Effects:    []di.EffectClass{di.EffectRead, di.EffectLocalMutation},
	}
}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{calendarIF.Provide(ctx.Repos.Calendar)}
}
