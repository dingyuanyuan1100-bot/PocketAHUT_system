package di

import (
	"context"
	"time"

	calendarIF "github.com/domye/campus/internal/calendar/interfaces"
	campusmapIF "github.com/domye/campus/internal/campusmap/interfaces"
	canteenIF "github.com/domye/campus/internal/canteen/interfaces"
	chaoxingApp "github.com/domye/campus/internal/chaoxing/application"
	chaoxingIF "github.com/domye/campus/internal/chaoxing/interfaces"
	classroomIF "github.com/domye/campus/internal/classroom/interfaces"
	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/credential"
	dormApp "github.com/domye/campus/internal/dorm/application"
	dormIF "github.com/domye/campus/internal/dorm/interfaces"
	electricityApp "github.com/domye/campus/internal/electricity/application"
	electricityIF "github.com/domye/campus/internal/electricity/interfaces"
	jwxtApp "github.com/domye/campus/internal/jwxt/application"
	jwxtIF "github.com/domye/campus/internal/jwxt/interfaces"
	laundryIF "github.com/domye/campus/internal/laundry/interfaces"
	libIF "github.com/domye/campus/internal/library/interfaces"
	wiseIF "github.com/domye/campus/internal/wise/interfaces"
	"github.com/domye/campus/internal/mail"
	mailStorage "github.com/domye/campus/storage/redis/mail"
	scheduleStorage "github.com/domye/campus/storage/redis/schedule"
	networkApp "github.com/domye/campus/internal/network/application"
	networkIF "github.com/domye/campus/internal/network/interfaces"
	newsApp "github.com/domye/campus/internal/news/application"
	newsIF "github.com/domye/campus/internal/news/interfaces"
	notificationIF "github.com/domye/campus/internal/notification/interfaces"
	perfApp "github.com/domye/campus/internal/perf_metrics/application"
	perfIF "github.com/domye/campus/internal/perf_metrics/interfaces"
	schedulerApp "github.com/domye/campus/internal/schedule/application"
	schedulerIF "github.com/domye/campus/internal/schedule/interfaces"
	"github.com/domye/campus/internal/shared"
	statusIF "github.com/domye/campus/internal/status/interfaces"
	userIF "github.com/domye/campus/internal/user/interfaces"
	"github.com/domye/campus/internal/vpncas"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/gopool"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/router"
	calendarDB "github.com/domye/campus/storage/database/calendar"
	campusmapDB "github.com/domye/campus/storage/database/campusmap"
	canteenDB "github.com/domye/campus/storage/database/canteen"
	commentDB "github.com/domye/campus/storage/database/comment"
	dormDB "github.com/domye/campus/storage/database/dorm"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	logDB "github.com/domye/campus/storage/database/log"
	notifDB "github.com/domye/campus/storage/database/notification"
	userDB "github.com/domye/campus/storage/database/user"
	"github.com/domye/campus/storage/redis"
	campusmapCache "github.com/domye/campus/storage/redis/campusmap"
	canteenCache "github.com/domye/campus/storage/redis/canteen"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
	jwxtCache "github.com/domye/campus/storage/redis/jwxt"
	newsCache "github.com/domye/campus/storage/redis/news"
	notifCache "github.com/domye/campus/storage/redis/notification"
	wiseCache "github.com/domye/campus/storage/redis/wise"
)

// Init 执行所有领域层的依赖装配。
func Init(in *Input) *Result {
	r := initRepos(in)

	// 创建 Logger 实例
	log := logger.NewLogger(r.logDB)

	// 通过构造函数注入 Logger 创建 Recorder
	recorder := shared.NewRecorder(log)

	svcs := initServices(in, r, recorder)
	registrants := initModules(in, r, svcs, recorder)
	registrants = append(registrants, initScheduler(in, r, svcs))
	return &Result{Registrants: registrants, Recorder: recorder, Logger: log}
}

// initRepos 初始化所有存储仓库。
func initRepos(in *Input) *repos {
	db := in.DB
	rdb := in.Redis
	rc := redis.NewClient(rdb)

	r := &repos{
		rc:               rc,
		calendarDB:       calendarDB.NewRepo(db),
		campusMapDB:      campusmapDB.NewRepo(db),
		campusMapCache:   campusmapCache.NewRepo(rc),
		canteenDB:        canteenDB.NewRepo(db),
		commentDB:        commentDB.NewRepo(db),
		dormDB:           dormDB.NewDormRepo(db),
		extSysUserDB:     extSysUserDB.NewExtUserRepo(db),
		logDB:            logDB.NewLogRepo(db),
		notifDB:          notifDB.NewRepo(db),
		userDB:           userDB.NewUserRepo(db),
		userSessionDB:    userDB.NewUserSessionRepo(db),
		userTaskConfigDB: userDB.NewUserTaskConfigRepo(db),
		userElecTaskDB:   userDB.NewUserElectricityTaskConfigRepo(db),
		userGradeTaskDB:  userDB.NewUserGradeTaskConfigRepo(db),

		canteenCache:   canteenCache.NewCanteenCacheRepo(rc),
		extSysUserCred: extSysUserCache.NewSysCredentialRepo(rc),
		newsCache:      newsCache.NewNewsCacheRepo(rc),
		jwxtCache:      jwxtCache.NewJwxtCacheRepo(rc),

		notifCache:     notifCache.NewNotificationCacheRepo(rc),
		wiseSessionCache: wiseCache.NewSessionCacheRepo(rc),
		perfDBRepo:     in.PerfDBRepo,
		perfRedisRepo:  in.PerfRedisRepo,
	}

	return r
}

// initServices 初始化跨模块共享的 Service 层依赖。
func initServices(in *Input, r *repos, recorder shared.Recorder) *services {
	proxyURL := in.Config.Client.HTTPProxy

	// 凭证解析器：封装 extSysUserRepo 依赖，各业务模块通过 seam 依赖此 module。
	credResolver := credential.NewResolver(r.extSysUserDB)

	casClient := in.ClientFactory.NewCasClient("https://cas.paas.ahut.edu.cn/cas/login")
	vpnCasSvc := vpncasApp.NewService(vpncas.NewVpnCasClient(in.ClientFactory.SharedTransport(), proxyURL), casClient, credResolver, r.extSysUserCred)

	mailSvc, err := mail.NewService(in.Config, in.ClientFactory.MailClient(), in.Templates.VerificationCode, mailStorage.NewCacheRepo(r.rc), r.userDB)
	if err != nil {
		logger.FatalLog("初始化邮箱验证码服务失败: " + err.Error())
		return nil
	}

	dormSvc := dormApp.NewService(in.Config, in.ClientFactory.NewDormClient(), recorder, r.dormDB, credResolver, r.extSysUserCred)
	elecClient := client.NewElectricityClient(in.ClientFactory.SharedTransport(), r.extSysUserCred, proxyURL, in.Config.Electricity.Username, in.Config.Electricity.Password)
	electricitySvc := electricityApp.NewService(&elecClient, r.dormDB)

	// 创建 adapter（vpn 只负责会话管理，外部系统逻辑由 adapter 封装）
	jwxtAdapter := vpncasApp.NewJwxtAdapter(vpnCasSvc)
	jwxtAppAdapter := vpncasApp.NewJwxtAppAdapter(vpnCasSvc)
	drcomAdapter := vpncasApp.NewDrComAdapter(vpnCasSvc)

	jwxtSvc := jwxtApp.NewService(in.ClientFactory.NewJwxtClient(), vpnCasSvc, jwxtAdapter, jwxtAppAdapter, credResolver, r.extSysUserCred, r.jwxtCache, in.Config.Client.JwxtVpnEnabled)

	chaoxingSvc := chaoxingApp.NewService(
		in.ClientFactory.NewChaoxingClient(time.Duration(in.Config.Chaoxing.Timeout)*time.Second),
		r.extSysUserCred,
		credResolver,
	)

	networkSvc := networkApp.NewService(drcomAdapter, credResolver, r.extSysUserCred)

	return &services{
		credResolver:   credResolver,
		casClient:      casClient,
		vpnCasSvc:      vpnCasSvc,
		mailSvc:        mailSvc,
		dormSvc:        dormSvc,
		electricitySvc: electricitySvc,
		jwxtSvc:        jwxtSvc,
		chaoxingSvc:    chaoxingSvc,
		networkSvc:     networkSvc,
	}
}

// initModules 初始化各模块 Handler 并收集 Registrant。
func initModules(in *Input, r *repos, svcs *services, recorder shared.Recorder) []router.Registrant {
	// perf_metrics 模块注册（返回多个 Registrant）
	// 使用 main 包传入的 PerfSvc（已在 main.go 中启动 flush loop），避免重复创建和双重 flush。
	// 传入 middleware.AdminAuth 避免 handler 直接依赖 middleware 造成循环导入
	perfSvc := in.PerfSvc
	if perfSvc == nil {
		perfSvc = perfApp.NewService(r.perfDBRepo, r.perfRedisRepo, in.Config.PerfMetrics)
	}
	perfRegs := perfIF.Provide(perfSvc, middleware.AdminAuth())

	return append([]router.Registrant{
		calendarIF.Provide(r.calendarDB),
		campusmapIF.Provide(r.campusMapDB, r.campusMapCache),
		canteenIF.Provide(r.canteenDB, r.canteenCache, r.commentDB, &r.userDB, in.Config.Canteen),
		classroomIF.Provide(in.ClientFactory),
		dormIF.Provide(svcs.dormSvc),
		electricityIF.Provide(svcs.electricitySvc),
		jwxtIF.Provide(svcs.jwxtSvc),
		laundryIF.Provide(in.ClientFactory, r.dormDB),
		libIF.Provide(in.ClientFactory),
		chaoxingIF.Provide(svcs.chaoxingSvc),
		newsIF.Provide(svcs.vpnCasSvc, newsApp.NewService(r.newsCache, in.ClientFactory.NewNewsClient(), svcs.vpnCasSvc)),
		networkIF.Provide(svcs.networkSvc),
		notificationIF.Provide(r.notifDB, r.notifCache),
		wiseIF.Provide(in.ClientFactory, svcs.casClient, svcs.credResolver, r.wiseSessionCache),
		statusIF.Provide(in.Shutdown, r.logDB),
		userIF.Provide(&userIF.ProvideDeps{
			Recorder:           recorder,
			MailSvc:            svcs.mailSvc,
			DormSvc:            svcs.dormSvc,
			JwxtSvc:            svcs.jwxtSvc,
			VpnCasSvc:          svcs.vpnCasSvc,
			ChaoxingSvc:        svcs.chaoxingSvc,
			Shutdown:           in.Shutdown,
			UserRepo:           &r.userDB,
			UserSessionRepo:    &r.userSessionDB,
			UserTaskConfigRepo: &r.userTaskConfigDB,
			ExtSysUserRepo:     r.extSysUserDB,
			JWTSecret:          in.Config.Auth.JWTSecret,
		}),
	}, perfRegs...)
}

// initScheduler 初始化调度器并返回其 Registrant。
func initScheduler(in *Input, r *repos, svcs *services) router.Registrant {
	taskConfigSvc := schedulerApp.NewTaskConfigService(
		&r.userDB,
		&r.userTaskConfigDB,
		&r.userElecTaskDB,
		&r.userGradeTaskDB)
	taskHandler := schedulerIF.NewHandler(nil, taskConfigSvc)

	if in.Config.Scheduler.Enabled {
		schedulerCfg := schedulerApp.SchedulerConfig{
			AirThreshold:  in.Config.Scheduler.AirThreshold,
			RoomThreshold: in.Config.Scheduler.RoomThreshold,
		}
		sch := schedulerApp.NewScheduler(schedulerCfg, schedulerApp.SchedulerDeps{
			ElectricityService: svcs.electricitySvc,
			JwxtService:        svcs.jwxtSvc,
			MailGW:             in.ClientFactory.MailClient(),
			CacheRepo:          scheduleStorage.NewCacheRepo(r.rc),
			UserRepo:           &r.userDB,
			UserTaskConfigRepo: &r.userTaskConfigDB,
			DormRepo:           r.dormDB,
		})
		if err := sch.SetElectricityTemplate(in.Templates.LowElectricity); err != nil {
			logger.SysError(err.Error())
		}
		if err := sch.SetGradeTemplate(in.Templates.GradeUpdate); err != nil {
			logger.SysError(err.Error())
		}
		taskHandler = schedulerIF.NewHandler(sch, taskConfigSvc)
		// 创建与应用程序关闭信号关联的生命周期 context
		schedCtx, schedCancel := context.WithCancel(context.Background())
		gopool.Go(func() {
			<-in.Shutdown
			schedCancel()
		})
		gopool.Go(func() { sch.Start(schedCtx) })
	}

	return schedulerIF.RegisterRoutes(taskHandler)
}
