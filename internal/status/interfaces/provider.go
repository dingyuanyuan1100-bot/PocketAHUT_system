package interfaces

import (
	"github.com/domye/campus/common"
	logDB "github.com/domye/campus/storage/database/log"
	"github.com/domye/campus/internal/status/application"
	"github.com/domye/campus/router"
)

func Provide(shutdown chan struct{}, logRepo *logDB.LogRepo) router.Registrant {
	svc := application.NewService(logRepo)
	common.Go(func() { svc.StartCleanup(shutdown) })
	return RegisterRoutes(NewHandler(svc))
}
