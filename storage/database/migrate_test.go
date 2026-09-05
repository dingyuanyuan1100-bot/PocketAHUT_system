package database

import (
	"errors"
	"reflect"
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

func TestRunMigrationStepsOrdersSequenceRepairBeforeReady(t *testing.T) {
	var order []string
	err := runMigrationSteps(
		func() error {
			order = append(order, "schema")
			return nil
		},
		func() error {
			order = append(order, "sequences")
			return nil
		},
		func() { order = append(order, "indexes") },
	)

	require.NoError(t, err)
	require.True(t, reflect.DeepEqual([]string{"schema", "sequences", "indexes"}, order), "migration correctness steps must finish before optional indexes")
}

func TestRunMigrationStepsFailsClosedOnSequenceRepair(t *testing.T) {
	var indexesRan bool
	sentinel := errors.New("sequence repair unavailable")
	err := runMigrationSteps(
		func() error { return nil },
		func() error { return sentinel },
		func() { indexesRan = true },
	)

	require.ErrorIs(t, err, sentinel)
	require.False(t, indexesRan, "startup must not continue past an unknown sequence state")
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
