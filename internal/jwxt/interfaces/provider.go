package interfaces

import (
	"github.com/domye/campus/router"
)

func Provide(svc ServiceInterface) router.Registrant {
	return RegisterRoutes(NewHandler(svc))
}
