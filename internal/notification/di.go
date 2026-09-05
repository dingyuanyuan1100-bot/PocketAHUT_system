package notification

import (
	"github.com/domye/campus/internal/di"
	notifIF "github.com/domye/campus/internal/notification/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (Module) Metadata() di.ModuleMetadata {
	return di.ModuleMetadata{
		ID: "notification", OwnerPath: "internal/notification",
		Access:     []di.AccessScope{di.AccessPublic, di.AccessAdmin},
		DataScopes: []di.DataScope{di.DataPublic, di.DataOperational},
		Effects:    []di.EffectClass{di.EffectRead, di.EffectLocalMutation},
	}
}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{notifIF.Provide(ctx.Repos.Notif, ctx.Repos.NotifCache)}
}
