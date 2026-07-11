package interfaces

import (
	"github.com/domye/campus/common"
	logDB "github.com/domye/campus/storage/database/log"
	"github.com/domye/campus/storage/redis/stats"
	"github.com/domye/campus/internal/stats/application"
	"github.com/domye/campus/router"
)

func Provide(shutdown chan struct{}, logRepo *logDB.LogRepo, statsRepo *stats.StatsRepo) router.Registrant {
	svc := application.NewService(logRepo, statsRepo)
	common.Go(func() { svc.StartCleanup(shutdown) })
	return RegisterRoutes(NewHandler(svc))
}
