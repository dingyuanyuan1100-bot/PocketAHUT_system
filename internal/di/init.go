package di

import (
	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/shared/oplog"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/router"
	"github.com/domye/campus/storage/redis"
)

// Init initializes the DI container from an explicit production module set.
func Init(in *Input, modules ...Module) *Result {
	// Build repos
	rc := redis.NewClient(in.Redis)
	repos := BuildRepositories(in.DB, rc)

	// Build shared logger & recorder
	logger.NewLogger(repos.Log)
	recorder := oplog.NewRecorder()

	// Build shared credential resolver
	credResolver := credential.NewResolver(repos.ExtSysUser)

	// Build cross-module services (VPN, CAS, adapters, business services)
	services := BuildSharedServices(in.ClientFactory, credResolver, repos.ExtSysUserCred, repos, in.Config, recorder)

	ctx := &Context{
		Background:    NewBackgroundWorkers(),
		Redis:         in.Redis,
		Config:        in.Config,
		Shutdown:      in.Shutdown,
		ClientFactory: in.ClientFactory,
		Templates:     in.Templates,
		Recorder:      recorder,
		Repos:         repos,
		Services:      services,
		PerfSvc:       in.PerfSvc,
	}

	// Build all modules
	var registrants []router.Registrant
	for _, m := range modules {
		registrants = append(registrants, m.Register(ctx)...)
	}

	return &Result{
		Registrants: registrants,
		Recorder:    recorder,
		Background:  ctx.Background,
	}
}
