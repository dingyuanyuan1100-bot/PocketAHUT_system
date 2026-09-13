package dorm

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

func TestGetDormBindingByUserID(t *testing.T) {
	mock, db, _ := newTestDB(t)
	repo := NewDormRepo(db)

	mock.ExpectQuery(`SELECT * FROM "dorm_bindings" WHERE user_id = $1 ORDER BY "dorm_bindings"."id" LIMIT $2`).
		WithArgs(7, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "xiaoqu", "ld_id", "room_no"}).AddRow(1, 7, "X", "A1", "101"))

	got, err := repo.GetDormBindingByUserID(context.Background(), 7)
	require.NoError(t, err)
	require.Equal(t, "A1", got.LdID)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUpsertDormBindingUsesOnConflictUpdate(t *testing.T) {
	mock, db, fixed := newTestDB(t)
	repo := NewDormRepo(db)

	mock.ExpectQuery(`INSERT INTO "dorm_bindings" ("user_id","xiaoqu","ld_id","room_no","created_at","updated_at") VALUES ($1,$2,$3,$4,$5,$6) ON CONFLICT ("user_id") DO UPDATE SET "xiaoqu"="excluded"."xiaoqu","ld_id"="excluded"."ld_id","room_no"="excluded"."room_no","updated_at"="excluded"."updated_at" RETURNING "id"`).
		WithArgs(7, "X", "A1", "101", fixed.Unix(), fixed.Unix()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	err := repo.UpsertDormBinding(context.Background(), &DormBinding{
		UserID: 7, Xiaoqu: "X", LdID: "A1", RoomNo: "101",
	})
	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDeleteDormBindingByUserID(t *testing.T) {
	mock, db, _ := newTestDB(t)
	repo := NewDormRepo(db)

	mock.ExpectExec(`DELETE FROM "dorm_bindings" WHERE user_id = $1`).
		WithArgs(7).
		WillReturnResult(sqlmock.NewResult(0, 1))

	require.NoError(t, repo.DeleteDormBinding(context.Background(), 7))
	require.NoError(t, mock.ExpectationsWereMet())
}
