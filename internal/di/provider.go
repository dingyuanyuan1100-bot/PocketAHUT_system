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
	newsApp "github.com/domye/campus/internal/news/application"
	newsIF "github.com/domye/campus/internal/news/interfaces"
	notificationIF "github.com/domye/campus/internal/notification/interfaces"
	schedulerApp "github.com/domye/campus/internal/scheduler/application"
	schedulerIF "github.com/domye/campus/internal/scheduler/interfaces"
	"github.com/domye/campus/internal/shared"
	statsIF "github.com/domye/campus/internal/stats/interfaces"
	userIF "github.com/domye/campus/internal/user/interfaces"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/router"
	canteenDB "github.com/domye/campus/storage/database/canteen"
	commentDB "github.com/domye/campus/storage/database/comment"
	dormDB "github.com/domye/campus/storage/database/dorm"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	logDB "github.com/domye/campus/storage/database/log"
	notifDB "github.com/domye/campus/storage/database/notification"
	userDB "github.com/domye/campus/storage/database/user"
	canteenCache "github.com/domye/campus/storage/redis/canteen"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
	jwxtCache "github.com/domye/campus/storage/redis/jwxt"
	kvCache "github.com/domye/campus/storage/redis/kv"
	newsCache "github.com/domye/campus/storage/redis/news"
	notifCache "github.com/domye/campus/storage/redis/notification"
	statsCache "github.com/domye/campus/storage/redis/stats"
	"gorm.io/gorm"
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
	DB            *gorm.DB
}

// Result DI 装配产物。
type Result struct {
	Registrants []router.Registrant
}

// Init 执行所有领域层的依赖装配。
func Init(in *Input) *Result {
	// ---------- 初始化 Repo 实例 ----------

	db := in.DB

	// DB repos
	canteenDBRepo := canteenDB.NewRepo(db)
	commentDBRepo := commentDB.NewRepo(db)
	dormDBRepo := dormDB.NewDormRepo(db)
	extSysUserDBRepo := extSysUserDB.NewExtUserRepo(db)
	logDBRepo := logDB.NewLogRepo(db)
	notifDBRepo := notifDB.NewRepo(db)
	userDBRepo := userDB.NewUserRepo(db)
	userSessionDBRepo := userDB.NewUserSessionRepo(db)
	userTaskConfigDBRepo := userDB.NewUserTaskConfigRepo(db)

	// Cache repos
	canteenCacheRepo := canteenCache.NewCanteenCacheRepo()
	extSysUserCredRepo := extSysUserCache.NewSysCredentialRepo()
	newsCacheRepo := newsCache.NewNewsCacheRepo()
	jwxtCacheRepo := jwxtCache.NewJwxtCacheRepo()
	kvCacheRepo := kvCache.NewKvRepo()
	notifCacheRepo := notifCache.NewNotificationCacheRepo()
	statsCacheRepo := statsCache.NewStatsRepo()

	// ---------- 跨模块共享 service 图 ----------

	vpnCasSvc := vpncasApp.NewService(in.ClientFactory.NewVpnCasClient(), extSysUserDBRepo, extSysUserCredRepo)

	mailSvc, err := mail.NewService(in.ClientFactory.MailClient(), in.Templates.VerificationCode)
	if err != nil {
		common.FatalLog("初始化邮箱验证码服务失败: " + err.Error())
		return nil
	}

	dormSvc := dormApp.NewService(in.ClientFactory.NewDormClient(), in.Recorder, dormDBRepo, extSysUserDBRepo, extSysUserCredRepo)
	electricitySvc := electricityApp.NewService(in.ClientFactory.NewElectricityClient(), dormDBRepo)

	var jwxtVpn *vpncasApp.Service
	if config.JwxtVpnEnabled() {
		jwxtVpn = vpnCasSvc
	}
	jwxtSvc := jwxtApp.NewService(in.ClientFactory.NewJwxtClient(), jwxtVpn, extSysUserDBRepo, extSysUserCredRepo, jwxtCacheRepo)

	// ---------- 模块级 Provide ----------

	registrants := []router.Registrant{
		campusmap.Provide(),
		canteenIF.Provide(canteenDBRepo, canteenCacheRepo),
		classroomIF.Provide(in.ClientFactory),
		commentIF.Provide(commentDBRepo, &userDBRepo),
		dormIF.Provide(dormSvc),
		electricityIF.Provide(electricitySvc),
		jwxtIF.Provide(jwxtSvc),
		laundryIF.Provide(in.ClientFactory, dormDBRepo),
		libIF.Provide(),
		newsIF.Provide(vpnCasSvc, newsApp.NewService(newsCacheRepo)),
		notificationIF.Provide(notifDBRepo, notifCacheRepo),
		statsIF.Provide(in.Shutdown, logDBRepo, statsCacheRepo),
		userIF.Provide(in.Recorder, mailSvc, dormSvc, jwxtSvc, vpnCasSvc, in.Shutdown, &userDBRepo, &userSessionDBRepo, &userTaskConfigDBRepo, extSysUserDBRepo),
	}

	// ---------- 调度器（条件注入 + 生命周期） ----------

	taskHandler := schedulerIF.NewHandler(nil, &userDBRepo, &userTaskConfigDBRepo)

	if config.SchedulerEnabled() {
		sch := schedulerApp.NewScheduler(electricitySvc, jwxtSvc, in.ClientFactory.MailClient(), kvCacheRepo, &userDBRepo, &userTaskConfigDBRepo, dormDBRepo, extSysUserDBRepo)
		if err := sch.SetElectricityTemplate(in.Templates.LowElectricity); err != nil {
			common.SysError(err.Error())
		}
		if err := sch.SetGradeTemplate(in.Templates.GradeUpdate); err != nil {
			common.SysError(err.Error())
		}
		schedulerIF.SetGlobalScheduler(sch)
		taskHandler = schedulerIF.NewHandler(sch, &userDBRepo, &userTaskConfigDBRepo)
		common.Go(func() { sch.Start(context.Background()) })
	}
	registrants = append(registrants, schedulerIF.RegisterRoutes(taskHandler))

	return &Result{Registrants: registrants}
}
