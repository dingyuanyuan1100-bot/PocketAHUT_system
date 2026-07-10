package database

import (
	"fmt"

	"github.com/domye/campus/common"
	"github.com/domye/campus/config"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// DB 全局数据库连接，初始化后由 InitDB 设置
var DB *gorm.DB

// GetDB 返回全局数据库连接
func GetDB() *gorm.DB {
	return DB
}

const (
	DriverMySQL    = "mysql"
	DriverPostgres = "postgres"
	DriverSQLite   = "sqlite"
)

// chooseDB 根据驱动类型初始化 GORM DB 连接
// 必须只传入 "postgres"!!! 因为其他数据库后端没测试过(´Д` )
func connectDB(dbType string) (*gorm.DB, error) {
	var dialector gorm.Dialector

	// 获取 DSN
	dsn := config.SQLDSN()

	switch dbType {
	case DriverPostgres:
		common.SysLog("使用 PostgreSQL 作为数据库")
		dialector = postgres.New(postgres.Config{
			DSN:                  dsn,
			PreferSimpleProtocol: true,
		})

	case DriverMySQL:
		common.SysLog("使用 MySQL 作为数据库")
		dialector = mysql.Open(dsn)

	case DriverSQLite:
		common.SysLog("使用 SQLite 作为数据库")
		dialector = sqlite.Open(dsn)

	default:
		return nil, fmt.Errorf("不支持的数据库类型: %s", dbType)
	}

	// 通用的 GORM 配置
	return gorm.Open(dialector, &gorm.Config{
		PrepareStmt: true, // 预编译 SQL，提高性能
	})
}
