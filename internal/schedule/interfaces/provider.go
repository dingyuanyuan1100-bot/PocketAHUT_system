package interfaces

import (
	"github.com/domye/campus/internal/schedule/application"
	"github.com/domye/campus/router"
)

// Provide 组装定时任务模块并返回 Registrant。
func Provide(taskConfigSvc *application.TaskConfigService) router.Registrant {
	return RegisterRoutes(NewHandler(taskConfigSvc))
}
