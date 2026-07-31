package database

import (
	"fmt"

	"github.com/domye/campus/pkg/logger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// connectDB 根据 DSN 初始化 GORM DB 连接（固定使用 PostgreSQL）。
func connectDB(dsn string) (*gorm.DB, error) {
	if dsn == "" {
		return nil, fmt.Errorf("数据库 DSN 未设置")
	}

	logger.SysLog("使用 PostgreSQL 作为数据库")
	return gorm.Open(postgres.New(postgres.Config{DSN: dsn}), &gorm.Config{
		PrepareStmt: true,
	})
}
