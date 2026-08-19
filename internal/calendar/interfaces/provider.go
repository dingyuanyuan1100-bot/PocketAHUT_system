package interfaces

import (
	"github.com/domye/campus/internal/calendar/application"
	"github.com/domye/campus/router"
	calendarDB "github.com/domye/campus/storage/database/calendar"
)

// Provide 组装校历模块的依赖并注册路由
func Provide(dbRepo calendarDB.RepoInterface) router.Registrant {
	return RegisterRoutes(NewHandler(application.NewService(dbRepo)))
}
