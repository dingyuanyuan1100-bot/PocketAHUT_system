package status

import (
	"github.com/domye/campus/internal/di"
	statusIF "github.com/domye/campus/internal/status/interfaces"
	"github.com/domye/campus/router"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	registerCleanup := func(done <-chan struct{}) { ctx.Background.Register("status_log_cleanup", done) }
	return []router.Registrant{statusIF.Provide(ctx.Shutdown, ctx.Repos.Log, registerCleanup)}
}
