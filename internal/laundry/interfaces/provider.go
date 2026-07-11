package interfaces

import (
	"github.com/domye/campus/client"
	dormDB "github.com/domye/campus/storage/database/dorm"
	"github.com/domye/campus/internal/laundry/application"
	"github.com/domye/campus/router"
)

func Provide(cf *client.ClientFactory, dormRepo *dormDB.DormRepo) router.Registrant {
	return RegisterRoutes(NewHandler(application.NewService(cf.NewLaundryClient(), dormRepo)))
}
