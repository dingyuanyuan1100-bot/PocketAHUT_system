package main

import (
	"context"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/domye/campus/config"
	"github.com/domye/campus/internal/credential"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

const migrationTestKey = "credential-migration-test-key"

func newMigrationDB(t *testing.T) (sqlmock.Sqlmock, *gorm.DB) {
	t.Helper()
	config.SetForTesting(config.Config{Database: config.DatabaseConfig{SysPasswordEncryptKey: migrationTestKey}})
	sqlDB, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		DisableAutomaticPing: true,
		Logger:               gormlogger.Default.LogMode(gormlogger.Silent),
	})
	require.NoError(t, err)
	return mock, db
}

func expectCredentialRows(mock sqlmock.Sqlmock, rows *sqlmock.Rows) {
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT "user_id","sys_code","password" FROM "sys_users"`)).
		WillReturnRows(rows)
}

func TestInspectAndMaybeMigrateReportOnlyDoesNotWrite(t *testing.T) {
	mock, db := newMigrationDB(t)
	current, err := credential.EncryptSysPassword("current-secret")
	require.NoError(t, err)

	expectCredentialRows(mock, sqlmock.NewRows([]string{"user_id", "sys_code", "password"}).
		AddRow("u1", "jwxt", current).
		AddRow("u2", "dorm", "legacy-plaintext"))

	stats, err := inspectAndMaybeMigrate(context.Background(), db, false)
	require.NoError(t, err)
	require.Equal(t, 1, stats.V1)
	require.Equal(t, 0, stats.LegacyCiphertext)
	require.Equal(t, 1, stats.LegacyPlaintext)
	require.Zero(t, stats.Migrated)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestInspectAndMaybeMigrateApplyUsesCompareAndSwap(t *testing.T) {
	mock, db := newMigrationDB(t)
	const old = "legacy-plaintext"
	expectCredentialRows(mock, sqlmock.NewRows([]string{"user_id", "sys_code", "password"}).
		AddRow("u1", "jwxt", old))
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "sys_users" SET "password"=$1 WHERE user_id = $2 AND sys_code = $3 AND password = $4`)).
		WithArgs(sqlmock.AnyArg(), "u1", "jwxt", old).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	stats, err := inspectAndMaybeMigrate(context.Background(), db, true)
	require.NoError(t, err)
	require.Equal(t, 1, stats.LegacyPlaintext)
	require.Equal(t, 1, stats.Migrated)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestInspectAndMaybeMigrateCASConflictRollsBack(t *testing.T) {
	mock, db := newMigrationDB(t)
	const old = "legacy-plaintext"
	expectCredentialRows(mock, sqlmock.NewRows([]string{"user_id", "sys_code", "password"}).
		AddRow("u1", "jwxt", old))
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "sys_users" SET "password"=$1 WHERE user_id = $2 AND sys_code = $3 AND password = $4`)).
		WithArgs(sqlmock.AnyArg(), "u1", "jwxt", old).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectRollback()

	_, err := inspectAndMaybeMigrate(context.Background(), db, true)
	require.ErrorContains(t, err, "changed concurrently")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestInspectAndMaybeMigrateRejectsTamperedV1(t *testing.T) {
	mock, db := newMigrationDB(t)
	current, err := credential.EncryptSysPassword("current-secret")
	require.NoError(t, err)
	last := current[len(current)-1]
	replacement := byte('A')
	if last == replacement {
		replacement = 'B'
	}
	tampered := current[:len(current)-1] + string(replacement)
	expectCredentialRows(mock, sqlmock.NewRows([]string{"user_id", "sys_code", "password"}).
		AddRow("u1", "jwxt", tampered))

	_, err = inspectAndMaybeMigrate(context.Background(), db, false)
	require.ErrorContains(t, err, "invalid authenticated credential row")
	require.NoError(t, mock.ExpectationsWereMet())
}
