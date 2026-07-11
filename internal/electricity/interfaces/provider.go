package interfaces

import (
	"github.com/domye/campus/internal/electricity/application"
	"github.com/domye/campus/router"
)

func Provide(svc *application.Service) router.Registrant {
	return RegisterRoutes(NewHandler(svc))
}
