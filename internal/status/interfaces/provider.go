package interfaces

import (
	"github.com/domye/campus/internal/status/application"
	"github.com/domye/campus/pkg/gopool"
	"github.com/domye/campus/router"
	logDB "github.com/domye/campus/storage/database/log"
)

// Provide 装配监控模块；onCleanupDone 用于登记日志清理协程的退出信号（可为 nil）。
func Provide(shutdown chan struct{}, logRepo *logDB.LogRepo, onCleanupDone func(<-chan struct{})) router.Registrant {
	svc := application.NewService(logRepo)
	done := make(chan struct{})
	if onCleanupDone != nil {
		onCleanupDone(done)
	}
	gopool.Go(func() {
		defer close(done)
		svc.StartCleanup(shutdown)
	})
	return RegisterRoutes(NewHandler(svc))
}
