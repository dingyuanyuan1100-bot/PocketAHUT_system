package perfmetrics

import (
	"github.com/domye/campus/internal/di"
	perfIF "github.com/domye/campus/internal/perf_metrics/interfaces"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return []router.Registrant{perfIF.Provide(ctx.PerfSvc, middleware.AdminAuth())}
}
