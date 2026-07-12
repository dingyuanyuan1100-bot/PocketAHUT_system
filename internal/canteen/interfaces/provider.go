package interfaces

import (
	canteenDB "github.com/domye/campus/storage/database/canteen"
	commentDB "github.com/domye/campus/storage/database/comment"
	canteenCache "github.com/domye/campus/storage/redis/canteen"
	userDB "github.com/domye/campus/storage/database/user"
	"github.com/domye/campus/internal/canteen/application"
	"github.com/domye/campus/router"
)

func Provide(dbRepo *canteenDB.Repo, cacheRepo *canteenCache.CanteenCacheRepo, commentDBRepo commentDB.RepoInterface, userDBRepo userDB.UserRepoInterface) router.Registrant {
	svc := application.NewService(dbRepo, cacheRepo)
	commentSvc := application.NewCommentService(commentDBRepo, userDBRepo)
	return RegisterRoutes(NewHandler(svc), NewCommentHandler(commentSvc))
}
