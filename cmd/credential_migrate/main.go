package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/credential"
	extsys "github.com/domye/campus/storage/database/ext_sys_user"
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
	apply := flag.Bool("apply", false, "rewrite legacy credential rows to enc:v1 (default is report-only)")
	requireZero := flag.Bool("require-zero-legacy", false, "exit non-zero if any legacy rows remain")
	flag.Parse()

	if err := config.Init(); err != nil {
		fatal("load config", err)
	}
	cfg := config.GetConfig()
	db, err := gorm.Open(postgres.Open(cfg.Database.DSN), &gorm.Config{})
	if err != nil {
		fatal("connect database", err)
	}
	if sqlDB, err := db.DB(); err == nil {
		defer sqlDB.Close()
	}

	stats, err := inspectAndMaybeMigrate(context.Background(), db, *apply)
	if err != nil {
		fatal("credential migration", err)
	}

	fmt.Printf("credential formats: v1=%d legacy_ciphertext=%d legacy_plaintext=%d migrated=%d\n",
		stats.V1, stats.LegacyCiphertext, stats.LegacyPlaintext, stats.Migrated)
	legacyRemaining := stats.LegacyCiphertext + stats.LegacyPlaintext
	if *apply {
		legacyRemaining -= stats.Migrated
	}
	if *requireZero && legacyRemaining != 0 {
		fmt.Fprintf(os.Stderr, "legacy credential rows remain: %d\n", legacyRemaining)
		os.Exit(2)
	}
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

func fatal(stage string, err error) {
	fmt.Fprintf(os.Stderr, "%s failed: %v\n", stage, err)
	os.Exit(1)
}
