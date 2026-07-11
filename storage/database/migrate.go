package database

import (
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/config"
	campusmapDB "github.com/domye/campus/storage/database/campusmap"
	canteenDB "github.com/domye/campus/storage/database/canteen"
	commentDB "github.com/domye/campus/storage/database/comment"
	dormDB "github.com/domye/campus/storage/database/dorm"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	logDB "github.com/domye/campus/storage/database/log"
	notificationDB "github.com/domye/campus/storage/database/notification"
	userDB "github.com/domye/campus/storage/database/user"
	"gorm.io/gorm"
)

// InitDB 初始化数据库连接并执行自动迁移
// 创建数据库连接，保存到全局 DB，然后执行 AutoMigrate
func InitDB() (*gorm.DB, error) {
	db, err := connectDB(DriverPostgres)
	if err != nil {
		common.FatalLog(err)
		return nil, err
	}

	if config.DebugEnabled() {
		db = db.Debug()
	}

	// 先配置连接池参数
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxIdleConns(config.SQLMaxIdleConns())
	sqlDB.SetMaxOpenConns(config.SQLMaxOpenConns())
	sqlDB.SetConnMaxLifetime(time.Second * time.Duration(config.SQLMaxLifetime()))

	// 连接健康检查
	if err := sqlDB.Ping(); err != nil {
		return nil, err
	}

	// 仅初始化需要全局 Default 的 repo（非 DI 场景：日志）
	initRepos(db)

	common.SysLog("数据库迁移已开始")
	return db, migrateDB(db)
}

// initRepos 初始化各子包默认仓库（供 logger/buffer.go 等非 DI 场景使用）
func initRepos(db *gorm.DB) {
	logDB.SetDB(db)
	campusmapDB.SetDB(db)
}

// migrateModels AutoMigrate 注册的全部模型，同时用于序列同步
var migrateModels = []any{
	&userDB.User{},
	&userDB.UserSession{},
	&extSysUserDB.SysUser{},
	&dormDB.DormBinding{},
	&logDB.LoginLog{},
	&logDB.OperationLog{},
	&canteenDB.DishCategory{},
	&canteenDB.Window{},
	&canteenDB.Dish{},
	&campusmapDB.Campus{},
	&campusmapDB.Category{},
	&campusmapDB.Place{},
	&campusmapDB.Entrance{},
	&campusmapDB.PlaceImage{},
	&campusmapDB.GraphVersion{},
	&campusmapDB.RouteNode{},
	&campusmapDB.RouteEdge{},
	&campusmapDB.RouteBenchmark{},
	&notificationDB.Notification{},
	&commentDB.Comment{},
	&userDB.UserTaskConfig{},
}

func migrateDB(db *gorm.DB) error {
	if err := db.AutoMigrate(migrateModels...); err != nil {
		return err
	}
	// 同步所有自增主键的序列，防止序列落后于已有数据导致 duplicate key 错误
	syncSequences(db)
	return nil
}

func syncSequences(db *gorm.DB) {
	for _, m := range migrateModels {
		stmt := &gorm.Statement{DB: db}
		_ = stmt.Parse(m)
		t := stmt.Table
		if t == "" {
			continue
		}

		var seqExists bool
		db.Raw("SELECT to_regclass($1) IS NOT NULL", t+"_id_seq").Scan(&seqExists)
		if !seqExists {
			continue
		}
		var maxID int64
		db.Table(t).Select("COALESCE(MAX(id), 0)").Scan(&maxID)
		nextVal := maxID + 1
		db.Exec("SELECT setval($1, $2, false)", t+"_id_seq", nextVal)
	}
}
