package database

import (
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/config"
	"gorm.io/gorm"

	canteenDB "github.com/domye/campus/storage/database/canteen"
	commentDB "github.com/domye/campus/storage/database/comment"
	dormDB "github.com/domye/campus/storage/database/dorm"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	logDB "github.com/domye/campus/storage/database/log"
	notificationDB "github.com/domye/campus/storage/database/notification"
	userDB "github.com/domye/campus/storage/database/user"
)

// InitDB 初始化数据库连接并执行自动迁移
// 创建数据库连接，保存到全局 DB，然后执行 AutoMigrate
func InitDB() (err error) {
	db, err := connectDB(DriverPostgres)
	if err != nil {
		common.FatalLog(err)
		return err
	}

	if config.DebugEnabled() {
		db = db.Debug()
	}

	// 保存到全局 DB 并初始化各子包默认仓库
	DB = db
	initRepos(db)

	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	sqlDB.SetMaxIdleConns(config.SQLMaxIdleConns())
	sqlDB.SetMaxOpenConns(config.SQLMaxOpenConns())
	sqlDB.SetConnMaxLifetime(time.Second * time.Duration(config.SQLMaxLifetime()))

	common.SysLog("数据库迁移已开始")
	return migrateDB(db)
}

// initRepos 初始化各子包默认仓库
func initRepos(db *gorm.DB) {
	userDB.SetDB(db)
	dormDB.SetDB(db)
	extSysUserDB.SetDB(db)
	logDB.SetDB(db)
	canteenDB.SetDB(db)
	commentDB.SetDB(db)
	notificationDB.SetDB(db)
}

func migrateDB(db *gorm.DB) error {
	err := db.AutoMigrate(
		&userDB.User{},
		&userDB.UserSession{},
		&extSysUserDB.SysUser{},
		&dormDB.DormBinding{},
		&logDB.LoginLog{},
		&logDB.OperationLog{},
		&canteenDB.DishCategory{},
		&canteenDB.Window{},
		&canteenDB.Dish{},
		&notificationDB.Notification{},
		&commentDB.Comment{},
		&userDB.UserTaskConfig{},
	)
	if err != nil {
		return err
	}
	// 同步所有自增主键的序列，防止序列落后于已有数据导致 duplicate key 错误
	syncSequences(db)
	return nil
}

func syncSequences(db *gorm.DB) {
	// 白名单：仅对已知表执行序列同步，防止 SQL 注入
	tables := []string{
		"users", "user_sessions", "sys_users", "dorm_bindings", "login_logs", "operation_logs",
		"dish_categories", "windows", "dishes", "notifications", "comments",
		"user_task_configs",
	}
	for _, t := range tables {
		// 跳过没有自增 id 主键的表（如复合主键表）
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
