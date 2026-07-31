package interfaces

import (
	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/library/application"
	"github.com/domye/campus/router"
)

func Provide(factory *client.ClientFactory) router.Registrant {
	return RegisterRoutes(NewHandler(application.NewService(factory.NewLibraryClient())))
}
