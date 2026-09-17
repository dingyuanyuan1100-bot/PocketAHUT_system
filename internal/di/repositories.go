package di

import (
	calendarDB "github.com/domye/campus/storage/database/calendar"
	campusmapDB "github.com/domye/campus/storage/database/campusmap"
	canteenDB "github.com/domye/campus/storage/database/canteen"
	commentDB "github.com/domye/campus/storage/database/comment"
	dormDB "github.com/domye/campus/storage/database/dorm"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
	logDB "github.com/domye/campus/storage/database/log"
	notifDB "github.com/domye/campus/storage/database/notification"
	userDB "github.com/domye/campus/storage/database/user"
	"github.com/domye/campus/storage/redis"
	campusmapCache "github.com/domye/campus/storage/redis/campusmap"
	canteenCache "github.com/domye/campus/storage/redis/canteen"
	dpaiCache "github.com/domye/campus/storage/redis/dpai"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
	jwxtCache "github.com/domye/campus/storage/redis/jwxt"
	mailStorage "github.com/domye/campus/storage/redis/mail"
	newsCache "github.com/domye/campus/storage/redis/news"
	notifCache "github.com/domye/campus/storage/redis/notification"
	wiseCache "github.com/domye/campus/storage/redis/wise"
	"gorm.io/gorm"
)

// Repositories holds all DB and Redis repos.
type Repositories struct {
	Calendar       *calendarDB.Repo
	CampusMap      *campusmapDB.Repo
	CampusMapCache *campusmapCache.Repo
	Canteen        *canteenDB.Repo
	CanteenCache   *canteenCache.CanteenCacheRepo
	Comment        *commentDB.Repo
	Dorm           *dormDB.DormRepo
	DpaiSession    *dpaiCache.SessionRepo
	ExtSysUser     *extSysUserDB.ExtUserRepo
	ExtSysUserCred *extSysUserCache.SysCredentialRepo
	Log            *logDB.LogRepo
	Notif          *notifDB.Repo
	NotifCache     *notifCache.NotificationCacheRepo
	User           userDB.UserRepo
	UserSession    userDB.UserSessionRepo
	UserTaskConfig userDB.UserTaskConfigRepo
	UserElecTask   userDB.UserElectricityTaskConfigRepo
	UserGradeTask  userDB.UserGradeTaskConfigRepo
	JwxtCache      *jwxtCache.JwxtCacheRepo
	MailCache      *mailStorage.CacheRepo
	NewsCache      *newsCache.NewsCacheRepo
	WiseCache      *wiseCache.SessionCacheRepo
}

// BuildRepositories constructs all DB/Redis repos.
func BuildRepositories(db *gorm.DB, rdb *redis.Client) *Repositories {
	return &Repositories{
		Calendar:       calendarDB.NewRepo(db),
		CampusMap:      campusmapDB.NewRepo(db),
		CampusMapCache: campusmapCache.NewRepo(rdb),
		Canteen:        canteenDB.NewRepo(db),
		CanteenCache:   canteenCache.NewCanteenCacheRepo(rdb),
		Comment:        commentDB.NewRepo(db),
		Dorm:           dormDB.NewDormRepo(db),
		DpaiSession:    dpaiCache.NewSessionRepo(rdb),
		ExtSysUser:     extSysUserDB.NewExtUserRepo(db),
		ExtSysUserCred: extSysUserCache.NewSysCredentialRepo(rdb),
		Log:            logDB.NewLogRepo(db),
		Notif:          notifDB.NewRepo(db),
		NotifCache:     notifCache.NewNotificationCacheRepo(rdb),
		User:           userDB.NewUserRepo(db),
		UserSession:    userDB.NewUserSessionRepo(db),
		UserTaskConfig: userDB.NewUserTaskConfigRepo(db),
		UserElecTask:   userDB.NewUserElectricityTaskConfigRepo(db),
		UserGradeTask:  userDB.NewUserGradeTaskConfigRepo(db),
		JwxtCache:      jwxtCache.NewJwxtCacheRepo(rdb),
		MailCache:      mailStorage.NewCacheRepo(rdb),
		NewsCache:      newsCache.NewNewsCacheRepo(rdb),
		WiseCache:      wiseCache.NewSessionCacheRepo(rdb),
	}
}
