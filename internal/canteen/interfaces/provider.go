package interfaces

import (
	canteenDB "github.com/domye/campus/storage/database/canteen"
	canteenCache "github.com/domye/campus/storage/redis/canteen"
	"github.com/domye/campus/internal/canteen/application"
	"github.com/domye/campus/router"
)

func Provide(dbRepo *canteenDB.Repo, cacheRepo *canteenCache.CanteenCacheRepo) router.Registrant {
	return RegisterRoutes(NewHandler(application.NewService(dbRepo, cacheRepo)))
}
