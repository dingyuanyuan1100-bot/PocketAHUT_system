package interfaces

import (
	commentDB "github.com/domye/campus/storage/database/comment"
	userDB "github.com/domye/campus/storage/database/user"
	"github.com/domye/campus/internal/comment/application"
	"github.com/domye/campus/router"
)

func Provide(dbRepo *commentDB.Repo, userRepo *userDB.UserRepo) router.Registrant {
	return RegisterRoutes(NewHandler(application.NewService(dbRepo, userRepo)))
}
