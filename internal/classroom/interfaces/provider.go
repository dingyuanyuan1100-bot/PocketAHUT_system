package interfaces

import (
	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/classroom/application"
	"github.com/domye/campus/router"
)

func Provide(cf *client.ClientFactory) router.Registrant {
	return RegisterRoutes(NewHandler(application.NewService(cf.NewClassroomClient())))
}
