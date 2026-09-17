package database

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/domye/campus/pkg/logger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// connectDB 根据 DSN 初始化 GORM DB 连接（固定使用 PostgreSQL）。
func connectDB(dsn string) (*gorm.DB, error) {
	if dsn == "" {
		return nil, fmt.Errorf("数据库 DSN 未设置")
	}

	logger.SysLog("使用 PostgreSQL 作为数据库")
	return gorm.Open(postgres.New(postgres.Config{DSN: dsn}), &gorm.Config{
		PrepareStmt: true,
		Logger:      sqlLogger(),
	})
}

// sqlLogger 与 gorm 默认 logger 等价，仅额外忽略「记录不存在」。
//
// 单记录查询未命中是仓储的正常结果，语义由 dbutil.ErrNotFound 显式承载，不是故障；
// 轮询类接口（如 GET /notification/latest）在无新数据时会高频未命中，以 Error 级别
// 打印会把日志冲掉。真实 SQL 故障仍照常输出——这里只静默 ORM 的 ErrRecordNotFound。
func sqlLogger() gormlogger.Interface {
	return gormlogger.New(log.New(os.Stdout, "\r\n", log.LstdFlags), gormlogger.Config{
		SlowThreshold:             200 * time.Millisecond,
		LogLevel:                  gormlogger.Warn,
		IgnoreRecordNotFoundError: true,
		Colorful:                  true,
	})
}
