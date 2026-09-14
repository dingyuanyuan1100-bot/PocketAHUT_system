package database

import (
	"fmt"
	"time"

	"github.com/domye/campus/pkg/logger"
	calendarDB "github.com/domye/campus/storage/database/calendar"
	campusmapDB "github.com/domye/campus/storage/database/campusmap"
	canteenDB "github.com/domye/campus/storage/database/canteen"
	commentDB "github.com/domye/campus/storage/database/comment"
	dormDB "github.com/domye/campus/storage/database/dorm"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
	logDB "github.com/domye/campus/storage/database/log"
	notificationDB "github.com/domye/campus/storage/database/notification"
	perfmetricsdb "github.com/domye/campus/storage/database/perf_metrics"
	userDB "github.com/domye/campus/storage/database/user"
	"gorm.io/gorm"
)

// InitOptions 数据库初始化参数。
type InitOptions struct {
	DSN          string
	MaxIdleConns int
	MaxOpenConns int
	MaxLifetime  int
	Debug        bool
	// AutoMigrate 是否在启动时执行 schema 自动迁移与序列同步。
	// 生产环境可由 database.auto_migrate 关闭，改由外部版本化迁移工具管理 DDL。
	AutoMigrate bool
}

// InitDB 初始化数据库连接，并按配置执行 schema 自动迁移。
func InitDB(opts InitOptions) (*gorm.DB, error) {
	db, err := connectDB(opts.DSN)
	if err != nil {
		logger.FatalLog(err)
		return nil, err
	}

	if opts.Debug {
		db = db.Debug()
	}

	// 先配置连接池参数
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxIdleConns(opts.MaxIdleConns)
	sqlDB.SetMaxOpenConns(opts.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Second * time.Duration(opts.MaxLifetime))

	// 连接健康检查
	if err := sqlDB.Ping(); err != nil {
		return nil, err
	}

	// 向 logger 注入日志仓库实例（非 DI 场景）
	logger.SetLogRepo(logDB.NewLogRepo(db))

	if !opts.AutoMigrate {
		// DDL 由外部迁移工具负责：本进程不做任何 schema 变更（也不启动序列同步）。
		logger.SysLog("已按配置跳过启动期 schema 自动迁移（database.auto_migrate=false）")
		return db, nil
	}

	logger.SysLog("数据库迁移已开始")
	return db, migrateDB(db)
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
	&campusmapDB.Category{},
	&campusmapDB.Place{},
	&calendarDB.CalendarEvent{},

	&notificationDB.Notification{},
	&commentDB.Comment{},
	&userDB.UserTaskConfig{},
	&userDB.UserElectricityTaskConfig{},
	&userDB.UserGradeTaskConfig{},
	&userDB.UserTaskRuntime{},

	&perfmetricsdb.PerfMetric{},
	&perfmetricsdb.MonitoredPath{},
}

func migrateDB(db *gorm.DB) error {
	if err := db.AutoMigrate(migrateModels...); err != nil {
		return fmt.Errorf("auto migrate schema: %w", err)
	}
	// Sequence state must be reconciled before startup proceeds; otherwise the
	// first post-startup insert can race with setval and collide with an
	// existing primary key. Index creation stays best-effort afterwards.
	if err := syncSequences(db, migrateModels); err != nil {
		return fmt.Errorf("synchronize database sequences: %w", err)
	}
	ensureTrgmIndexes(db)
	return nil
}

// ensureTrgmIndexes 为经常使用 LIKE/ILIKE 搜索的文本列创建 pg_trgm GIN 索引。
// 使用 IF NOT EXISTS，可安全重复执行。
func ensureTrgmIndexes(db *gorm.DB) {
	indexes := []struct {
		table string
		col   string
		name  string
	}{
		{"windows", "name", "idx_windows_name_trgm"},
		{"dishes", "name", "idx_dishes_name_trgm"},
		{"map_places", "name", "idx_map_places_name_trgm"},
		{"map_places", "description", "idx_map_places_desc_trgm"},
	}
	for _, idx := range indexes {
		sql := "CREATE INDEX IF NOT EXISTS " + idx.name +
			" ON " + idx.table + " USING GIN (" + idx.col + " gin_trgm_ops)"
		if err := db.Exec(sql).Error; err != nil {
			// 若 pg_trgm 扩展未安装，索引创建会失败。不阻塞启动，仅打警告日志。
			logger.SysError("创建全文搜索索引失败 (" + idx.name + "): " + err.Error())
		}
	}
}

func syncSequences(db *gorm.DB, models []any) error {
	for _, m := range models {
		stmt := &gorm.Statement{DB: db}
		if err := stmt.Parse(m); err != nil {
			return fmt.Errorf("parse migration model %T: %w", m, err)
		}
		t := stmt.Table
		if t == "" {
			continue
		}

		seqName := t + "_id_seq"
		var seqExists bool
		if err := db.Raw("SELECT to_regclass($1) IS NOT NULL", seqName).Scan(&seqExists).Error; err != nil {
			return fmt.Errorf("check sequence %s: %w", seqName, err)
		}
		if !seqExists {
			continue
		}

		var maxID int64
		if err := db.Table(t).Select("COALESCE(MAX(id), 0)").Scan(&maxID).Error; err != nil {
			return fmt.Errorf("read max id for %s: %w", t, err)
		}
		nextVal := maxID + 1
		if err := db.Exec("SELECT setval($1, $2, false)", seqName, nextVal).Error; err != nil {
			return fmt.Errorf("set sequence %s: %w", seqName, err)
		}
	}
	return nil
}
