package perfmetrics

import (
	"github.com/domye/campus/internal/di"
	"github.com/domye/campus/internal/perf_metrics/application"
	perfIF "github.com/domye/campus/internal/perf_metrics/interfaces"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/router"
	perfmetricsdb "github.com/domye/campus/storage/database/perf_metrics"
	perfmetricsredis "github.com/domye/campus/storage/redis/perf_metrics"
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
	perfSvc := ctx.PerfSvc
	if perfSvc == nil {
		perfSvc = application.NewService(ctx.PerfDBRepo.(*perfmetricsdb.Repo), ctx.PerfRedisRepo.(*perfmetricsredis.Repo), ctx.Config.PerfMetrics)
	}
	return perfIF.Provide(perfSvc.(*application.Service), middleware.AdminAuth())
}
