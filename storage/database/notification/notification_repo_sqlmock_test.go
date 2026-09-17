package notification

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/domye/campus/pkg/dbutil"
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

func TestCreateNotification(t *testing.T) {
	mock, db, fixed := newTestDB(t)
	repo := NewRepo(db)

	mock.ExpectQuery(`INSERT INTO "notifications" ("title","content","status","created_at","updated_at") VALUES ($1,$2,$3,$4,$5) RETURNING "id"`).
		WithArgs("t", "c", "published", fixed, fixed).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	require.NoError(t, repo.Create(context.Background(), &Notification{
		Title: "t", Content: "c", Status: "published",
	}))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetNotificationByID(t *testing.T) {
	mock, db, _ := newTestDB(t)
	repo := NewRepo(db)

	mock.ExpectQuery(`SELECT * FROM "notifications" WHERE id = $1 ORDER BY "notifications"."id" LIMIT $2`).
		WithArgs(5, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "title"}).AddRow(5, "t"))

	got, err := repo.GetByID(context.Background(), 5)
	require.NoError(t, err)
	require.Equal(t, "t", got.Title)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdateNotificationSavesAllColumns(t *testing.T) {
	mock, db, fixed := newTestDB(t)
	repo := NewRepo(db)

	mock.ExpectExec(`UPDATE "notifications" SET "title"=$1,"content"=$2,"status"=$3,"created_at"=$4,"updated_at"=$5 WHERE "id" = $6`).
		WithArgs("t2", "c2", "draft", fixed, fixed, 5).
		WillReturnResult(sqlmock.NewResult(0, 1))

	require.NoError(t, repo.Update(context.Background(), &Notification{
		ID: 5, Title: "t2", Content: "c2", Status: "draft",
		CreatedAt: fixed, UpdatedAt: fixed,
	}))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDeleteNotificationByID(t *testing.T) {
	mock, db, _ := newTestDB(t)
	repo := NewRepo(db)

	mock.ExpectExec(`DELETE FROM "notifications" WHERE "notifications"."id" = $1`).
		WithArgs(5).
		WillReturnResult(sqlmock.NewResult(0, 1))

	require.NoError(t, repo.Delete(context.Background(), 5))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCountNotificationByStatus(t *testing.T) {
	mock, db, _ := newTestDB(t)
	repo := NewRepo(db)

	mock.ExpectQuery(`SELECT count(*) FROM "notifications" WHERE status = $1`).
		WithArgs("published").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))

	total, err := repo.Count(context.Background(), "published")
	require.NoError(t, err)
	require.Equal(t, int64(3), total)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetLatestPublishedFiltersStatus(t *testing.T) {
	mock, db, _ := newTestDB(t)
	repo := NewRepo(db)

	mock.ExpectQuery(`SELECT * FROM "notifications" WHERE status = $1 ORDER BY created_at DESC,"notifications"."id" LIMIT $2`).
		WithArgs("published", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "title"}).AddRow(1, "latest"))

	got, err := repo.GetLatestPublished(context.Background())
	require.NoError(t, err)
	require.Equal(t, "latest", got.Title)
	require.NoError(t, mock.ExpectationsWereMet())
}

// TestGetLatestPublishedNotFoundReturnsSentinel 无已发布通知时返回契约哨兵，
// 而非裸 gorm.ErrRecordNotFound：上层用 dbutil.IsNotFound 判定「正常状态」，
// 判定不到会把它当查询故障报 500。
func TestGetLatestPublishedNotFoundReturnsSentinel(t *testing.T) {
	mock, db, _ := newTestDB(t)
	repo := NewRepo(db)

	mock.ExpectQuery(`SELECT * FROM "notifications" WHERE status = $1 ORDER BY created_at DESC,"notifications"."id" LIMIT $2`).
		WithArgs("published", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	_, err := repo.GetLatestPublished(context.Background())
	require.ErrorIs(t, err, dbutil.ErrNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

// TestGetLatestPublishedSinceNotFoundReturnsSentinel 客户端带 since 查询无新公告（最常见路径）。
func TestGetLatestPublishedSinceNotFoundReturnsSentinel(t *testing.T) {
	mock, db, _ := newTestDB(t)
	repo := NewRepo(db)

	since := time.Date(2026, 9, 8, 11, 5, 24, 0, time.UTC)
	mock.ExpectQuery(`SELECT * FROM "notifications" WHERE status = $1 AND created_at >= $2 ORDER BY created_at DESC,"notifications"."id" LIMIT $3`).
		WithArgs("published", since, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	_, err := repo.GetLatestPublishedSince(context.Background(), since)
	require.ErrorIs(t, err, dbutil.ErrNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}
