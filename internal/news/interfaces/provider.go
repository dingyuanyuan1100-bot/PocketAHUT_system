package interfaces

import (
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/internal/news/application"
	"github.com/domye/campus/router"
)

func Provide(vpnSvc *vpncasApp.Service, svc *application.Service) router.Registrant {
	svc.SetVpnClient(vpnSvc)
	return RegisterRoutes(NewHandler(svc))
}
