package notification

import (
	"github.com/domye/campus/internal/di"
	notifIF "github.com/domye/campus/internal/notification/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{notifIF.Provide(ctx.Repos.Notif, ctx.Repos.NotifCache)}
}

func init() {
	di.Register(Module{})
}
