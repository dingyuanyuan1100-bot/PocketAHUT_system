package interfaces

import (
	"github.com/domye/campus/internal/news/application"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/router"
)

func Provide(vpnSvc *vpncasApp.Service, svc *application.Service) router.Registrant {
	return RegisterRoutes(NewHandler(svc))
}
