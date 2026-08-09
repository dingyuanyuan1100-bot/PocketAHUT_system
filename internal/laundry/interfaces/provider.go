package interfaces

import (
	"github.com/domye/campus/internal/laundry/application"
	"github.com/domye/campus/router"
	dormDB "github.com/domye/campus/storage/database/dorm"
	"github.com/domye/campus/internal/client"
)

func Provide(cf *client.ClientFactory, dormRepo dormDB.DormRepoInterface) router.Registrant {
	return RegisterRoutes(NewHandler(application.NewService(cf.NewLaundryClient(), cf.NewQiekjClient(), dormRepo)))
}
