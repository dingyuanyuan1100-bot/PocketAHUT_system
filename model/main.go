package model

import (
	"time"

	"github.com/domye/campus/common"
	"github.com/domye/campus/env"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func chooseDB(envName string, isLog bool) (*gorm.DB, error) {
	dsn := env.SQLDSN()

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
		sqlDB.SetMaxIdleConns(env.SQLMaxIdleConns())
		sqlDB.SetMaxOpenConns(env.SQLMaxOpenConns())
		sqlDB.SetConnMaxLifetime(time.Second * time.Duration(env.SQLMaxLifetime()))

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
