package dbutil

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type widget struct {
	ID   uint
	Name string
}

func (widget) TableName() string { return "widgets" }

func newTestDB(t *testing.T) (sqlmock.Sqlmock, *gorm.DB) {
	t.Helper()

	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		SkipDefaultTransaction: true,
		DisableAutomaticPing:   true,
	})
	require.NoError(t, err)
	return mock, db
}

// TestFirstRecord_Hit 命中时返回记录。
func TestFirstRecord_Hit(t *testing.T) {
	mock, db := newTestDB(t)
	mock.ExpectQuery(`SELECT .* FROM "widgets"`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name"}).AddRow(7, "w"))

	got, err := FirstRecord[widget](db)
	require.NoError(t, err)
	require.Equal(t, "w", got.Name)
}

// TestFirstRecord_NotFound 未命中时返回 ErrNotFound，而非 gorm 私有错误。
func TestFirstRecord_NotFound(t *testing.T) {
	mock, db := newTestDB(t)
	mock.ExpectQuery(`SELECT .* FROM "widgets"`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name"}))

	_, err := FirstRecord[widget](db)
	require.ErrorIs(t, err, ErrNotFound)
}

// TestFirstRecord_DBError 查询失败原样上抛，不得被误判为「记录不存在」。
func TestFirstRecord_DBError(t *testing.T) {
	mock, db := newTestDB(t)
	boom := errors.New("connection refused")
	mock.ExpectQuery(`SELECT .* FROM "widgets"`).WillReturnError(boom)

	_, err := FirstRecord[widget](db)
	require.ErrorIs(t, err, boom)
	require.NotErrorIs(t, err, ErrNotFound)
}
