package di

import (
	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/shared"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/router"
	"github.com/domye/campus/storage/redis"
)

// modules holds all registered business modules.
var modules []Module

// Register adds a module to the DI container.
func Register(m Module) {
	modules = append(modules, m)
}

// Init initializes the DI container and builds all modules.
func Init(in *Input) *Result {
	// Build repos
	rc := redis.NewClient(in.Redis)
	repos := BuildRepositories(in.DB, rc)

	// Build shared logger & recorder
	log := logger.NewLogger(repos.Log)
	recorder := shared.NewRecorder(log)

	// Build shared credential resolver
	credResolver := credential.NewResolver(repos.ExtSysUser)

	// Build cross-module services (VPN, CAS, adapters, business services)
	services, err := BuildSharedServices(in.ClientFactory, credResolver, repos.ExtSysUserCred, repos, in.Config, in.Templates.VerificationCode)
	if err != nil {
		logger.FatalLog("初始化共享服务失败: " + err.Error())
		return nil
	}

	ctx := &Context{
		DB:            in.DB,
		Redis:         in.Redis,
		Config:        in.Config,
		Shutdown:      in.Shutdown,
		ClientFactory: in.ClientFactory,
		Templates:     in.Templates,
		Logger:        log,
		Recorder:      recorder,
		Repos:         repos,
		Services:      services,
		PerfDBRepo:    in.PerfDBRepo,
		PerfRedisRepo: in.PerfRedisRepo,
		PerfSvc:       in.PerfSvc,
	}

	// Build all modules
	var registrants []router.Registrant
	for _, m := range modules {
		registrants = append(registrants, m.Register(ctx)...)
	}

	return &Result{
		Registrants:   registrants,
		Recorder:      recorder,
		Logger:        log,
		SchedulerDone: ctx.SchedulerDone,
	}
}
