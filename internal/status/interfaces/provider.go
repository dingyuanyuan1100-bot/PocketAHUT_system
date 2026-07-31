package interfaces

import (
	"github.com/domye/campus/internal/status/application"
	"github.com/domye/campus/pkg/gopool"
	"github.com/domye/campus/router"
	logDB "github.com/domye/campus/storage/database/log"
)

func Provide(shutdown chan struct{}, logRepo *logDB.LogRepo) router.Registrant {
	svc := application.NewService(logRepo)
	gopool.Go(func() { svc.StartCleanup(shutdown) })
	return RegisterRoutes(NewHandler(svc))
}
