package di

import (
	"context"

	"github.com/domye/campus/client"
	"github.com/domye/campus/common"
	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/campusmap"
	canteenIF "github.com/domye/campus/internal/canteen/interfaces"
	classroomIF "github.com/domye/campus/internal/classroom/interfaces"
	commentIF "github.com/domye/campus/internal/comment/interfaces"
	dormApp "github.com/domye/campus/internal/dorm/application"
	dormIF "github.com/domye/campus/internal/dorm/interfaces"
	electricityApp "github.com/domye/campus/internal/electricity/application"
	electricityIF "github.com/domye/campus/internal/electricity/interfaces"
	jwxtApp "github.com/domye/campus/internal/jwxt/application"
	jwxtIF "github.com/domye/campus/internal/jwxt/interfaces"
	laundryIF "github.com/domye/campus/internal/laundry/interfaces"
	libIF "github.com/domye/campus/internal/library/interfaces"
	"github.com/domye/campus/internal/mail"
	newsIF "github.com/domye/campus/internal/news/interfaces"
	notificationIF "github.com/domye/campus/internal/notification/interfaces"
	schedulerApp "github.com/domye/campus/internal/scheduler/application"
	schedulerIF "github.com/domye/campus/internal/scheduler/interfaces"
	"github.com/domye/campus/internal/shared"
	statsIF "github.com/domye/campus/internal/stats/interfaces"
	userIF "github.com/domye/campus/internal/user/interfaces"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/router"
)

// Templates 传递由 go:embed 注入的模板字节。
type Templates struct {
	VerificationCode []byte
	LowElectricity   []byte
	GradeUpdate      []byte
}

// Input DI 装配所需的外部资源（由 main 包提供）。
type Input struct {
	ClientFactory *client.ClientFactory
	Recorder      *shared.Recorder
	Shutdown      chan struct{}
	Templates     Templates
}

// Result DI 装配产物。
type Result struct {
	Registrants []router.Registrant
}

// Init 执行所有领域层的依赖装配。
func Init(in *Input) *Result {
	// ---------- 跨模块共享 service 图 ----------

	vpnCasSvc := vpncasApp.NewService(in.ClientFactory.NewVpnCasClient())

	mailSvc, err := mail.NewService(in.ClientFactory.MailClient(), in.Templates.VerificationCode)
	if err != nil {
		common.FatalLog("初始化邮箱验证码服务失败: " + err.Error())
		return nil
	}

	dormSvc := dormApp.NewService(in.ClientFactory.NewDormClient(), in.Recorder)
	electricitySvc := electricityApp.NewService(in.ClientFactory.NewElectricityClient())

	var jwxtVpn *vpncasApp.Service
	if config.JwxtVpnEnabled() {
		jwxtVpn = vpnCasSvc
	}
	jwxtSvc := jwxtApp.NewService(in.ClientFactory.NewJwxtClient(), jwxtVpn)

	// ---------- 模块级 Provide ----------

	registrants := []router.Registrant{
		campusmap.Provide(),
		canteenIF.Provide(),
		classroomIF.Provide(in.ClientFactory),
		commentIF.Provide(),
		dormIF.Provide(dormSvc),
		electricityIF.Provide(electricitySvc),
		jwxtIF.Provide(jwxtSvc),
		laundryIF.Provide(in.ClientFactory),
		libIF.Provide(),
		newsIF.Provide(vpnCasSvc),
		notificationIF.Provide(),
		statsIF.Provide(in.Shutdown),
		userIF.Provide(in.Recorder, mailSvc, dormSvc, jwxtSvc, vpnCasSvc, in.Shutdown),
	}

	// ---------- 调度器（条件注入 + 生命周期） ----------

	taskHandler := schedulerIF.NewHandler(nil)

	if config.SchedulerEnabled() {
		sch := schedulerApp.NewScheduler(electricitySvc, jwxtSvc, in.ClientFactory.MailClient())
		if err := sch.SetElectricityTemplate(in.Templates.LowElectricity); err != nil {
			common.SysError(err.Error())
		}
		if err := sch.SetGradeTemplate(in.Templates.GradeUpdate); err != nil {
			common.SysError(err.Error())
		}
		schedulerIF.SetGlobalScheduler(sch)
		taskHandler = schedulerIF.NewHandler(sch)
		common.Go(func() { sch.Start(context.Background()) })
	}
	registrants = append(registrants, schedulerIF.RegisterRoutes(taskHandler))

	return &Result{Registrants: registrants}
}
