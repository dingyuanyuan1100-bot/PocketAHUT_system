package interfaces

import (
	chaoxingApp "github.com/domye/campus/internal/chaoxing/application"
	dormApp "github.com/domye/campus/internal/dorm/application"
	jwxtApp "github.com/domye/campus/internal/jwxt/application"
	"github.com/domye/campus/internal/mail"
	"github.com/domye/campus/internal/shared"
	userApp "github.com/domye/campus/internal/user/application"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/pkg/gopool"
	"github.com/domye/campus/router"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	userDB "github.com/domye/campus/storage/database/user"
)

// ProvideDeps 聚合 user 模块 Provide 所需的所有依赖。
type ProvideDeps struct {
	Recorder           shared.Recorder
	MailSvc            *mail.Service
	DormSvc            *dormApp.Service
	JwxtSvc            *jwxtApp.Service
	VpnCasSvc          *vpncasApp.Service
	ChaoxingSvc        *chaoxingApp.Service
	Shutdown           chan struct{}
	UserRepo           *userDB.UserRepo
	UserSessionRepo    *userDB.UserSessionRepo
	UserTaskConfigRepo *userDB.UserTaskConfigRepo
	ExtSysUserRepo     *extSysUserDB.ExtUserRepo
	JWTSecret          string
}

func Provide(deps *ProvideDeps) router.Registrant {
	svc := userApp.NewService(userApp.ServiceDeps{
		Recorder:           deps.Recorder,
		MailSvc:            deps.MailSvc,
		UserRepo:           deps.UserRepo,
		UserSessionRepo:    deps.UserSessionRepo,
		UserTaskConfigRepo: deps.UserTaskConfigRepo,
		ExtSysUserRepo:     deps.ExtSysUserRepo,
		JWTSecret:          deps.JWTSecret,
	})
	gopool.Go(func() { svc.StartAuthTokenCleanup(deps.Shutdown) })
	return RegisterRoutes(NewHandler(svc, deps.MailSvc), NewSysBindHandler(svc, userApp.NewBindCoordinator(svc, deps.DormSvc, deps.JwxtSvc, deps.VpnCasSvc, deps.ChaoxingSvc)))
}
