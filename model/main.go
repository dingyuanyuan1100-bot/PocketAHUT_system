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

func chooseDB(envName string, isLog bool) (*gorm.DB, error) {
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
	gormDB, err := chooseDB("SQL_DSN", false)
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
		&SysUser{},
		&DormBinding{},
		&LoginLog{},
		&OperationLog{},
		&DishCategory{},
		&Window{},
		&Dish{},
		&Synonym{},
		&VoteTask{},
		&VoteRecord{},
		&WindowRanking{},
	)
	if err != nil {
		return err
	}
	// 同步所有自增主键的序列，防止序列落后于已有数据导致 duplicate key 错误
	syncSequences()
	return nil
}

func syncSequences() {
	tables := []string{"users", "sys_users", "dorm_bindings", "login_logs", "operation_logs",
		"dish_categories", "windows", "dishes", "synonyms", "vote_tasks", "vote_records", "window_rankings"}
	for _, t := range tables {
		var maxID int64
		db.Raw("SELECT COALESCE(MAX(id), 0) FROM \"" + t + "\"").Scan(&maxID)
		nextVal := maxID + 1
		db.Exec("SELECT setval($1, $2, false)", t+"_id_seq", nextVal)
	}
}
