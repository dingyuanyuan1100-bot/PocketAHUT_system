package interfaces

import (
	"github.com/domye/campus/client"
	"github.com/domye/campus/internal/laundry/application"
	"github.com/domye/campus/router"
)

func Provide(cf *client.ClientFactory) router.Registrant {
	return RegisterRoutes(NewHandler(application.NewService(cf.NewLaundryClient())))
}
