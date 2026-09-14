package schedule

import (
	"context"

	"github.com/domye/campus/internal/di"
	"github.com/domye/campus/internal/schedule/application"
	schedulerIF "github.com/domye/campus/internal/schedule/interfaces"
	"github.com/domye/campus/pkg/gopool"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/router"
	"github.com/domye/campus/storage/redis"
	scheduleStorage "github.com/domye/campus/storage/redis/schedule"
)

type Module struct{}

func (m Module) Register(ctx *di.Context) []router.Registrant {
	taskConfigSvc := application.NewTaskConfigService(
		&ctx.Repos.User,
		&ctx.Repos.UserTaskConfig,
		&ctx.Repos.UserElecTask,
		&ctx.Repos.UserGradeTask,
	)
	taskHandler := schedulerIF.NewHandler(nil, taskConfigSvc)

	if ctx.Config.Scheduler.Enabled {
		schedulerCfg := application.SchedulerConfig{
			AirThreshold:  ctx.Config.Scheduler.AirThreshold,
			RoomThreshold: ctx.Config.Scheduler.RoomThreshold,
		}
		sch := application.NewScheduler(schedulerCfg, application.SchedulerDeps{
			ElectricityService: ctx.Services.ElectricitySvc,
			JwxtService:        ctx.Services.JwxtSvc,
			MailGW:             ctx.ClientFactory.MailClient(),
			CacheRepo:          scheduleStorage.NewCacheRepo(redis.NewClient(ctx.Redis)),
			UserRepo:           &ctx.Repos.User,
			UserTaskConfigRepo: &ctx.Repos.UserTaskConfig,
			DormRepo:           ctx.Repos.Dorm,
		})
		if err := sch.SetElectricityTemplate(ctx.Templates.LowElectricity); err != nil {
			logger.FatalLog("设置电费邮件模板失败: " + err.Error())
		}
		if err := sch.SetGradeTemplate(ctx.Templates.GradeUpdate); err != nil {
			logger.FatalLog("设置成绩邮件模板失败: " + err.Error())
		}
		taskHandler = schedulerIF.NewHandler(sch, taskConfigSvc)
		schedCtx, schedCancel := context.WithCancel(context.Background())
		gopool.Go(func() {
			<-ctx.Shutdown
			schedCancel()
		})
		gopool.Go(func() { sch.Start(schedCtx) })
		ctx.Background.Register("scheduler", sch.Done())
	}

	return []router.Registrant{schedulerIF.RegisterRoutes(taskHandler)}
}
