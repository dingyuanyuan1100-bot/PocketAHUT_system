package comment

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

func TestCreateComment(t *testing.T) {
	mock, db, fixed := newTestDB(t)
	repo := NewRepo(db)

	mock.ExpectQuery(`INSERT INTO "comments" ("window_id","user_id","content","status","created_at") VALUES ($1,$2,$3,$4,$5) RETURNING "id"`).
		WithArgs(3, 4, "hi", 1, fixed).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	require.NoError(t, repo.Create(context.Background(), &Comment{
		WindowID: 3, UserID: 4, Content: "hi", Status: 1,
	}))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestListByWindowCountsThenFetchesApproved(t *testing.T) {
	mock, db, _ := newTestDB(t)
	repo := NewRepo(db)

	mock.ExpectQuery(`SELECT count(*) FROM "comments" WHERE window_id = $1 AND status = $2`).
		WithArgs(3, CommentStatusApproved).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))
	mock.ExpectQuery(`SELECT * FROM "comments" WHERE window_id = $1 AND status = $2 ORDER BY created_at desc LIMIT $3`).
		WithArgs(3, CommentStatusApproved, 10).
		WillReturnRows(sqlmock.NewRows([]string{"id", "window_id", "content"}).AddRow(1, 3, "a").AddRow(2, 3, "b"))

	total, comments, err := repo.ListByWindow(context.Background(), 3, 1, 10)
	require.NoError(t, err)
	require.Equal(t, int64(2), total)
	require.Len(t, comments, 2)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDeleteCommentScopedByUser(t *testing.T) {
	mock, db, _ := newTestDB(t)
	repo := NewRepo(db)

	mock.ExpectExec(`DELETE FROM "comments" WHERE id = $1 AND user_id = $2`).
		WithArgs(9, 4).
		WillReturnResult(sqlmock.NewResult(0, 1))

	affected, err := repo.Delete(context.Background(), 9, 4)
	require.NoError(t, err)
	require.Equal(t, int64(1), affected)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestApproveCommentGuardsPendingStatus(t *testing.T) {
	mock, db, _ := newTestDB(t)
	repo := NewRepo(db)

	mock.ExpectExec(`UPDATE "comments" SET "status"=$1 WHERE id = $2 AND status = $3`).
		WithArgs(CommentStatusApproved, 9, CommentStatusPending).
		WillReturnResult(sqlmock.NewResult(0, 1))

	affected, err := repo.Approve(context.Background(), 9, CommentStatusApproved)
	require.NoError(t, err)
	require.Equal(t, int64(1), affected)
	require.NoError(t, mock.ExpectationsWereMet())
}
