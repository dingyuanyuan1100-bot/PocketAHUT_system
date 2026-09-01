package di

import (
	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/client"
	chaoxingApp "github.com/domye/campus/internal/chaoxing/application"
	"github.com/domye/campus/internal/credential"
	dormApp "github.com/domye/campus/internal/dorm/application"
	electricityApp "github.com/domye/campus/internal/electricity/application"
	jwxtApp "github.com/domye/campus/internal/jwxt/application"
	"github.com/domye/campus/internal/mail"
	networkApp "github.com/domye/campus/internal/network/application"
	perfApp "github.com/domye/campus/internal/perf_metrics/application"
	"github.com/domye/campus/internal/shared"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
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
	perfmetricsdb "github.com/domye/campus/storage/database/perf_metrics"
	userDB "github.com/domye/campus/storage/database/user"
	campusmapCache "github.com/domye/campus/storage/redis/campusmap"
	canteenCache "github.com/domye/campus/storage/redis/canteen"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
	jwxtCache "github.com/domye/campus/storage/redis/jwxt"
	newsCache "github.com/domye/campus/storage/redis/news"
	notifCache "github.com/domye/campus/storage/redis/notification"
	perfredis "github.com/domye/campus/storage/redis/perf_metrics"
	wiseCache "github.com/domye/campus/storage/redis/wise"
	storageRedis "github.com/domye/campus/storage/redis"
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

// Templates 传递由 go:embed 注入的模板字节。
type Templates struct {
	VerificationCode []byte
	LowElectricity   []byte
	GradeUpdate      []byte
}

// repos 聚合所有存储仓库依赖。
type repos struct {
	rc               *storageRedis.Client
	calendarDB       *calendarDB.Repo
	campusMapDB      *campusmapDB.Repo
	campusMapCache   *campusmapCache.Repo
	canteenDB        *canteenDB.Repo
	commentDB        *commentDB.Repo
	dormDB           *dormDB.DormRepo
	extSysUserDB     *extSysUserDB.ExtUserRepo
	logDB            *logDB.LogRepo
	notifDB          *notifDB.Repo
	userDB           userDB.UserRepo
	userSessionDB    userDB.UserSessionRepo
	userTaskConfigDB userDB.UserTaskConfigRepo
	userElecTaskDB   userDB.UserElectricityTaskConfigRepo
	userGradeTaskDB  userDB.UserGradeTaskConfigRepo

	canteenCache   *canteenCache.CanteenCacheRepo
	extSysUserCred *extSysUserCache.SysCredentialRepo
	newsCache      *newsCache.NewsCacheRepo
	jwxtCache      *jwxtCache.JwxtCacheRepo
	notifCache     *notifCache.NotificationCacheRepo
	wiseSessionCache *wiseCache.SessionCacheRepo
	perfDBRepo       *perfmetricsdb.Repo
	perfRedisRepo    *perfredis.Repo
}

// services 聚合跨模块共享的 Service 层依赖。
type services struct {
	credResolver   *credential.Resolver
	casClient      *client.CasClient
	vpnCasSvc      *vpncasApp.Service
	mailSvc        *mail.Service
	dormSvc        *dormApp.Service
	electricitySvc *electricityApp.Service
	jwxtSvc        *jwxtApp.Service
	chaoxingSvc    *chaoxingApp.Service
	networkSvc     *networkApp.Service
}

// Input DI 装配所需的外部资源（由 main 包提供）。
type Input struct {
	ClientFactory *client.ClientFactory
	Config        *config.Config
	Shutdown      chan struct{}
	Templates     Templates
	DB            *gorm.DB
	Redis         *redis.Client
	PerfDBRepo    *perfmetricsdb.Repo
	PerfRedisRepo *perfredis.Repo
	PerfSvc       *perfApp.Service
}

// Result DI 装配产物。
type Result struct {
	Registrants []router.Registrant
	// Recorder 操作/登录日志记录器（DI 创建，已注入 Logger）。
	Recorder shared.Recorder
	// Logger 由 DI 创建的独立日志实例，
	// main 关闭流程负责调用 Stop 完成最终 flush，避免缓冲日志丢失。
	Logger *logger.Logger
}
