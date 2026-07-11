package interfaces

import (
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/internal/news/application"
	"github.com/domye/campus/router"
)

func Provide(vpnSvc *vpncasApp.Service) router.Registrant {
	svc := application.NewService()
	svc.SetVpnClient(vpnSvc)
	return RegisterRoutes(NewHandler(svc))
}
