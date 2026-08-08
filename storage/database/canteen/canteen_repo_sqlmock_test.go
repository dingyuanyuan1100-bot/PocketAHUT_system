package canteen

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// newTestDB 构造 sqlmock + gorm，固定时间源以保证自动时间戳可断言。
// 关闭默认事务（SkipDefaultTransaction）使单条 SQL 直连 mock，便于验证语句与参数。
func newTestDB(t *testing.T) (sqlmock.Sqlmock, *gorm.DB, time.Time) {
	t.Helper()
	fixed := time.Date(2026, 8, 8, 12, 0, 0, 0, time.UTC)

	sqlDB, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		SkipDefaultTransaction: true,
		NowFunc:                func() time.Time { return fixed },
		DisableAutomaticPing:   true,
	})
	require.NoError(t, err)
	return mock, db, fixed
}

func TestGetWindowByID(t *testing.T) {
	mock, db, _ := newTestDB(t)
	repo := NewRepo(db)

	mock.ExpectQuery(`SELECT * FROM "windows" WHERE "windows"."id" = $1 ORDER BY "windows"."id" LIMIT $2`).
		WithArgs(5, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name"}).AddRow(5, "W"))

	got, err := repo.GetWindowByID(context.Background(), 5)
	require.NoError(t, err)
	require.Equal(t, "W", got.Name)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCreateWindow(t *testing.T) {
	mock, db, fixed := newTestDB(t)
	repo := NewRepo(db)

	mock.ExpectQuery(`INSERT INTO "windows" ("canteen_id","campus_id","name","desc","status","created_at") VALUES ($1,$2,$3,$4,$5,$6) RETURNING "id"`).
		WithArgs(1, 2, "W", nil, 1, fixed).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	require.NoError(t, repo.CreateWindow(context.Background(), &Window{
		CanteenID: 1, CampusID: 2, Name: "W", Status: 1,
	}))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdateWindowBindsMapThenWhereID(t *testing.T) {
	mock, db, _ := newTestDB(t)
	repo := NewRepo(db)

	mock.ExpectExec(`UPDATE "windows" SET "name"=$1,"status"=$2 WHERE id = $3`).
		WithArgs("W2", 0, 5).
		WillReturnResult(sqlmock.NewResult(0, 1))

	require.NoError(t, repo.UpdateWindow(context.Background(), 5, map[string]any{
		"name": "W2", "status": 0,
	}))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDeleteWindowByID(t *testing.T) {
	mock, db, _ := newTestDB(t)
	repo := NewRepo(db)

	mock.ExpectExec(`DELETE FROM "windows" WHERE "windows"."id" = $1`).
		WithArgs(5).
		WillReturnResult(sqlmock.NewResult(0, 1))

	require.NoError(t, repo.DeleteWindow(context.Background(), 5))
	require.NoError(t, mock.ExpectationsWereMet())
}
