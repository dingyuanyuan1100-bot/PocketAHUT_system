package perfmetrics

import (
	"github.com/domye/campus/internal/di"
	perfIF "github.com/domye/campus/internal/perf_metrics/interfaces"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
)

type Module struct{}

func (Module) Metadata() di.ModuleMetadata {
	return di.ModuleMetadata{
		ID: "perf_metrics", OwnerPath: "internal/perf_metrics",
		Access:     []di.AccessScope{di.AccessPublic, di.AccessAdmin},
		DataScopes: []di.DataScope{di.DataOperational},
		Effects:    []di.EffectClass{di.EffectRead, di.EffectLocalMutation, di.EffectBackground},
	}
}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	return perfIF.Provide(ctx.PerfSvc, middleware.AdminAuth())
}
