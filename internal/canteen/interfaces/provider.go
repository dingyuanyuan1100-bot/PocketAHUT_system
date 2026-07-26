package interfaces

import (
	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/canteen/application"
	"github.com/domye/campus/router"
	canteenDB "github.com/domye/campus/storage/database/canteen"
	commentDB "github.com/domye/campus/storage/database/comment"
	userDB "github.com/domye/campus/storage/database/user"
	canteenCache "github.com/domye/campus/storage/redis/canteen"
)

func Provide(dbRepo canteenDB.RepoInterface, cacheRepo canteenCache.CacheRepoInterface, commentDBRepo commentDB.RepoInterface, userDBRepo userDB.UserRepoInterface, canteenCfg config.CanteenConfig) router.Registrant {
	ttlCfg := application.TTLConfigFromApp(canteenCfg)
	svc := application.NewService(dbRepo, cacheRepo, ttlCfg)
	commentSvc := application.NewCommentService(commentDBRepo, userDBRepo, dbRepo)
	return RegisterRoutes(NewHandler(svc), NewCommentHandler(commentSvc))
}
