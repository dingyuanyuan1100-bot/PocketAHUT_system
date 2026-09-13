package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/credential"
	extsys "github.com/domye/campus/storage/database/extsysuser"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type migrationStats struct {
	V1               int
	LegacyCiphertext int
	LegacyPlaintext  int
	Migrated         int
}

func main() {
	os.Exit(run())
}

// run 执行迁移流程并返回退出码。拆出独立函数是为了让 sqlDB 的 defer 能正常执行：
// 直接写在 main 里的 os.Exit 会跳过所有 defer。
func run() int {
	apply := flag.Bool("apply", false, "rewrite legacy credential rows to enc:v1 (default is report-only)")
	requireZero := flag.Bool("require-zero-legacy", false, "exit non-zero if any legacy rows remain")
	flag.Parse()

	if err := config.Init(); err != nil {
		return fail("load config", err)
	}
	cfg := config.GetConfig()
	db, err := gorm.Open(postgres.Open(cfg.Database.DSN), &gorm.Config{})
	if err != nil {
		return fail("connect database", err)
	}
	if sqlDB, err := db.DB(); err == nil {
		defer sqlDB.Close()
	}

	stats, err := inspectAndMaybeMigrate(context.Background(), db, *apply)
	if err != nil {
		return fail("credential migration", err)
	}

	fmt.Printf("credential formats: v1=%d legacy_ciphertext=%d legacy_plaintext=%d migrated=%d\n",
		stats.V1, stats.LegacyCiphertext, stats.LegacyPlaintext, stats.Migrated)
	legacyRemaining := stats.LegacyCiphertext + stats.LegacyPlaintext
	if *apply {
		legacyRemaining -= stats.Migrated
	}
	if *requireZero && legacyRemaining != 0 {
		fmt.Fprintf(os.Stderr, "legacy credential rows remain: %d\n", legacyRemaining)
		return 2
	}
	return 0
}

func inspectAndMaybeMigrate(ctx context.Context, db *gorm.DB, apply bool) (migrationStats, error) {
	var rows []extsys.SysUser
	if err := db.WithContext(ctx).
		Select("user_id", "sys_code", "password").
		Find(&rows).Error; err != nil {
		return migrationStats{}, err
	}

	var stats migrationStats
	migrate := func(tx *gorm.DB) error {
		for _, row := range rows {
			format, err := credential.InspectStoredSysPassword(row.Password)
			if err != nil {
				return fmt.Errorf("invalid authenticated credential row: %w", err)
			}
			switch format {
			case credential.PasswordFormatV1:
				stats.V1++
			case credential.PasswordFormatLegacyCiphertext:
				stats.LegacyCiphertext++
			case credential.PasswordFormatLegacyPlaintext:
				stats.LegacyPlaintext++
			}

			if !apply || format == credential.PasswordFormatV1 {
				continue
			}
			upgraded, _, changed, err := credential.UpgradeStoredSysPassword(row.Password)
			if err != nil {
				return err
			}
			if !changed {
				continue
			}

			// Optimistic compare-and-swap: never overwrite a credential concurrently
			// changed by a user binding/login while this migration is running.
			result := tx.WithContext(ctx).Model(&extsys.SysUser{}).
				Where("user_id = ? AND sys_code = ? AND password = ?", row.UserID, row.SysCode, row.Password).
				Update("password", upgraded)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected != 1 {
				return fmt.Errorf("credential row changed concurrently; aborting transaction")
			}
			stats.Migrated++
		}
		return nil
	}

	if apply {
		if err := db.WithContext(ctx).Transaction(migrate); err != nil {
			return migrationStats{}, err
		}
	} else if err := migrate(db); err != nil {
		return migrationStats{}, err
	}
	return stats, nil
}

// fail 打印阶段错误并返回失败退出码。
func fail(stage string, err error) int {
	fmt.Fprintf(os.Stderr, "%s failed: %v\n", stage, err)
	return 1
}
