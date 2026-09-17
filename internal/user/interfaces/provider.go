package interfaces

import (
	"github.com/domye/campus/internal/mail"
	"github.com/domye/campus/internal/shared/oplog"
	"github.com/domye/campus/internal/user/application"
	"github.com/domye/campus/internal/user/domain"
	"github.com/domye/campus/pkg/gopool"
	"github.com/domye/campus/router"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
	userDB "github.com/domye/campus/storage/database/user"
)

// ProvideDeps 聚合 user 模块 Provide 所需的所有依赖。
type ProvideDeps struct {
	Recorder           oplog.Recorder
	MailSvc            *mail.Service
	Binders            map[string]domain.SystemBinder
	Shutdown           chan struct{}
	UserRepo           *userDB.UserRepo
	UserSessionRepo    *userDB.UserSessionRepo
	UserTaskConfigRepo *userDB.UserTaskConfigRepo
	ExtSysUserRepo     *extSysUserDB.ExtUserRepo
	JWTSecret          string
	// RegisterBackground 登记后台清理协程的退出信号（由组合根注入，关闭时统一等待）。
	RegisterBackground func(name string, done <-chan struct{})
}

func Provide(deps *ProvideDeps) router.Registrant {
	svc := application.NewService(application.ServiceDeps{
		Recorder:           deps.Recorder,
		MailSvc:            deps.MailSvc,
		UserRepo:           deps.UserRepo,
		UserSessionRepo:    deps.UserSessionRepo,
		UserTaskConfigRepo: deps.UserTaskConfigRepo,
		ExtSysUserRepo:     deps.ExtSysUserRepo,
		JWTSecret:          deps.JWTSecret,
	})
	cleanupDone := make(chan struct{})
	if deps.RegisterBackground != nil {
		deps.RegisterBackground("user_token_cleanup", cleanupDone)
	}
	gopool.Go(func() {
		defer close(cleanupDone)
		svc.StartAuthTokenCleanup(deps.Shutdown)
	})

	coordinator := application.NewBindCoordinator(svc, deps.Binders)

	return RegisterRoutes(
		NewHandler(svc, deps.MailSvc),
		NewSysBindHandler(svc, coordinator),
	)
}
