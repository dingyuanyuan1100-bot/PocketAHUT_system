package interfaces

import (
	"github.com/domye/campus/common"
	dormApp "github.com/domye/campus/internal/dorm/application"
	jwxtApp "github.com/domye/campus/internal/jwxt/application"
	"github.com/domye/campus/internal/mail"
	"github.com/domye/campus/internal/shared"
	userApp "github.com/domye/campus/internal/user/application"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/router"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	userDB "github.com/domye/campus/storage/database/user"
)

func Provide(recorder *shared.Recorder, mailSvc *mail.Service, dormSvc *dormApp.Service, jwxtSvc *jwxtApp.Service, vpnCasSvc *vpncasApp.Service, shutdown chan struct{}, userRepo *userDB.UserRepo, userSessionRepo *userDB.UserSessionRepo, userTaskConfigRepo *userDB.UserTaskConfigRepo, extSysUserRepo *extSysUserDB.ExtUserRepo) router.Registrant {
	svc := userApp.NewService(recorder, mailSvc, userRepo, userSessionRepo, userTaskConfigRepo, extSysUserRepo)
	common.Go(func() { svc.StartAuthTokenCleanup(shutdown) })
	return RegisterRoutes(NewHandler(svc, mailSvc), NewSysBindHandler(svc, dormSvc, jwxtSvc, vpnCasSvc))
}
