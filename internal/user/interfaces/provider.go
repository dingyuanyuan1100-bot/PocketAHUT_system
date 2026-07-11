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
)

func Provide(recorder *shared.Recorder, mailSvc *mail.Service, dormSvc *dormApp.Service, jwxtSvc *jwxtApp.Service, vpnCasSvc *vpncasApp.Service, shutdown chan struct{}) router.Registrant {
	svc := userApp.NewService(recorder, mailSvc)
	common.Go(func() { svc.StartAuthTokenCleanup(shutdown) })
	return RegisterRoutes(NewHandler(svc, mailSvc, dormSvc, jwxtSvc, vpnCasSvc))
}
