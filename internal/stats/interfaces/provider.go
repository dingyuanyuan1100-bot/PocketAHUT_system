package interfaces

import (
	"github.com/domye/campus/common"
	"github.com/domye/campus/internal/stats/application"
	"github.com/domye/campus/router"
)

func Provide(shutdown chan struct{}) router.Registrant {
	svc := application.NewService()
	common.Go(func() { svc.StartCleanup(shutdown) })
	return RegisterRoutes(NewHandler(svc))
}
