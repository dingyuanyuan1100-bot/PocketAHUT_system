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
	// 调度器未启用时注入 noop 队列：配置照常落库，接口层无需判空。
	queue := application.NewNoopTaskQueue()
	if ctx.Config.Scheduler.Enabled {
		queue = startScheduler(ctx)
	}

	taskConfigSvc := application.NewTaskConfigService(application.TaskConfigDeps{
		UserRepo:           &ctx.Repos.User,
		UserTaskConfigRepo: &ctx.Repos.UserTaskConfig,
		UserElecTaskRepo:   &ctx.Repos.UserElecTask,
		UserGradeTaskRepo:  &ctx.Repos.UserGradeTask,
		Queue:              queue,
	})

	return []router.Registrant{schedulerIF.RegisterRoutes(schedulerIF.NewHandler(taskConfigSvc))}
}

// startScheduler 构造并启动调度器，返回可注入 TaskConfigService 的队列能力。
func startScheduler(ctx *di.Context) application.TaskQueue {
	sch := application.NewScheduler(application.SchedulerConfig{
		AirThreshold:  ctx.Config.Scheduler.AirThreshold,
		RoomThreshold: ctx.Config.Scheduler.RoomThreshold,
	}, application.SchedulerDeps{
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
	schedCtx, schedCancel := context.WithCancel(context.Background())
	gopool.Go(func() {
		<-ctx.Shutdown
		schedCancel()
	})
	gopool.Go(func() { sch.Start(schedCtx) })
	ctx.Background.Register("scheduler", sch.Done())
	return sch
}
