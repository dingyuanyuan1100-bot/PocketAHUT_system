package database

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

type sequenceProbe struct {
	ID int64
}

func (sequenceProbe) TableName() string { return "sequence_probes" }

func newMigrationMockDB(t *testing.T) (sqlmock.Sqlmock, *gorm.DB) {
	t.Helper()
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

func TestSyncSequencesRepairsExistingSequence(t *testing.T) {
	mock, db := newMigrationMockDB(t)
	mock.ExpectQuery(`SELECT to_regclass\(\$1\) IS NOT NULL`).
		WithArgs("sequence_probes_id_seq").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectQuery(`SELECT COALESCE\(MAX\(id\), 0\) FROM "sequence_probes"`).
		WillReturnRows(sqlmock.NewRows([]string{"coalesce"}).AddRow(int64(41)))
	mock.ExpectExec(`SELECT setval\(\$1, \$2, false\)`).
		WithArgs("sequence_probes_id_seq", int64(42)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	require.NoError(t, syncSequences(db, []any{&sequenceProbe{}}))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestSyncSequencesPropagatesProbeFailure(t *testing.T) {
	mock, db := newMigrationMockDB(t)
	sentinel := errors.New("db unavailable")
	mock.ExpectQuery(`SELECT to_regclass\(\$1\) IS NOT NULL`).
		WithArgs("sequence_probes_id_seq").
		WillReturnError(sentinel)

	err := syncSequences(db, []any{&sequenceProbe{}})
	require.ErrorIs(t, err, sentinel)
	require.NoError(t, mock.ExpectationsWereMet())
}
