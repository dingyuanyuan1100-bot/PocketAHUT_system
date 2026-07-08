package model

import (
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var db *gorm.DB

func GetDB() *gorm.DB {
	return db
}

func chooseDB() (*gorm.DB, error) {
	dsn := config.SQLDSN()

	// 使用 PostgreSQL
	common.SysLog("使用 PostgreSQL 作为数据库")

	return gorm.Open(postgres.New(postgres.Config{
		DSN:                  dsn,
		PreferSimpleProtocol: true, //禁用隐式预处理语句的使用
	}), &gorm.Config{
		PrepareStmt: true, // precompile SQL
	})

}

func InitDB() (err error) {
	gormDB, err := chooseDB()
	if err == nil {
		if config.DebugEnabled() {
			gormDB = gormDB.Debug()
		}
		db = gormDB

		sqlDB, err := db.DB()
		if err != nil {
			return err
		}
		sqlDB.SetMaxIdleConns(config.SQLMaxIdleConns())
		sqlDB.SetMaxOpenConns(config.SQLMaxOpenConns())
		sqlDB.SetConnMaxLifetime(time.Second * time.Duration(config.SQLMaxLifetime()))

		common.SysLog("数据库迁移已开始")
		err = migrateDB()
		return err
	} else {
		common.FatalLog(err)
	}
	return err
}

func migrateDB() error {

	err := db.AutoMigrate(
		&User{},
		&UserSession{},
		&SysUser{},
		&DormBinding{},
		&LoginLog{},
		&OperationLog{},
		&DishCategory{},
		&Window{},
		&Dish{},

		&Notification{},
		&Comment{},
		&UserTaskConfig{},
	)
	if err != nil {
		return err
	}
	// 同步所有自增主键的序列，防止序列落后于已有数据导致 duplicate key 错误
	syncSequences()
	return nil
}

func syncSequences() {
	// 白名单：仅对已知表执行序列同步，防止 SQL 注入
	tables := []string{"users", "user_sessions", "sys_users", "dorm_bindings", "login_logs", "operation_logs",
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
