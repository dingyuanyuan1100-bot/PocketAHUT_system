package model

import (
	"os"
	"time"

	"github.com/domye/campus/common"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var commonGroupCol string
var commonKeyCol string
var commonTrueVal string
var commonFalseVal string

func initCol() {
	// 初始化常用列名

	commonGroupCol = `"group"`
	commonKeyCol = `"key"`
	commonTrueVal = "true"
	commonFalseVal = "false"
}

var DB *gorm.DB

var LOG_DB *gorm.DB

func chooseDB(envName string, isLog bool) (*gorm.DB, error) {
	defer func() {
		initCol()
	}()
	dsn := os.Getenv(envName)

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
	db, err := chooseDB("SQL_DSN", false)
	if err == nil {
		if common.DebugEnabled {
			db = db.Debug()
		}
		DB = db

		sqlDB, err := DB.DB()
		if err != nil {
			return err
		}
		sqlDB.SetMaxIdleConns(common.GetEnvOrDefault("SQL_MAX_IDLE_CONNS", 100))
		sqlDB.SetMaxOpenConns(common.GetEnvOrDefault("SQL_MAX_OPEN_CONNS", 1000))
		sqlDB.SetConnMaxLifetime(time.Second * time.Duration(common.GetEnvOrDefault("SQL_MAX_LIFETIME", 60)))

		common.SysLog("数据库迁移已开始")
		err = migrateDB()
		return err
	} else {
		common.FatalLog(err)
	}
	return err
}

func migrateDB() error {

	err := DB.AutoMigrate(
		&User{},
		&SysUser{},
		&DormBinding{},
	)
	if err != nil {
		return err
	}
	return nil
}
