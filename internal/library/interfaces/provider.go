package interfaces

import (
	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/library/application"
	"github.com/domye/campus/router"
)

func Provide() router.Registrant {
	return RegisterRoutes(NewHandler(application.NewService(config.GetConfig().Client.HTTPProxy)))
}
