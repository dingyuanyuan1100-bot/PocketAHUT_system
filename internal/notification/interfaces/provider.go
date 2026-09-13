package interfaces

import (
	"github.com/domye/campus/internal/notification/application"
	"github.com/domye/campus/router"
	notifDB "github.com/domye/campus/storage/database/notification"
	notifCache "github.com/domye/campus/storage/redis/notification"
)

func Provide(dbRepo *notifDB.Repo, cacheRepo *notifCache.NotificationCacheRepo) router.Registrant {
	return RegisterRoutes(NewHandler(application.NewService(dbRepo, cacheRepo)))
}
