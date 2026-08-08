package log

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

func TestListLoginLogsBindsAllFilterArgsInOrder(t *testing.T) {
	mock, db, _ := newTestDB(t)
	repo := NewLogRepo(db)

	success := 1
	filter := LoginLogFilter{
		UserID: "u1", Success: &success, LoginType: 1,
		StartDate: "2026-08-01", EndDate: "2026-08-08",
	}
	const countSQL = `SELECT count(*) FROM "login_logs" WHERE user_id = $1 AND success = $2 AND type = $3 AND created_at >= $4 AND created_at <= $5`
	const listSQL = `SELECT * FROM "login_logs" WHERE user_id = $1 AND success = $2 AND type = $3 AND created_at >= $4 AND created_at <= $5 ORDER BY created_at desc LIMIT $6`

	mock.ExpectQuery(countSQL).
		WithArgs("u1", 1, 1, "2026-08-01", "2026-08-08 23:59:59").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(listSQL).
		WithArgs("u1", 1, 1, "2026-08-01", "2026-08-08 23:59:59", 20).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id"}).AddRow(1, "u1"))

	total, logs, err := repo.ListLoginLogs(context.Background(), filter, 1, 20)
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.Len(t, logs, 1)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBatchDeleteTableStopsWhenNoRowsAffected(t *testing.T) {
	mock, db, fixed := newTestDB(t)
	repo := NewLogRepo(db)

	// RowsAffected=0 终止循环，避免无限 DELETE。
	mock.ExpectExec(`DELETE FROM login_logs WHERE id IN (SELECT id FROM login_logs WHERE created_at < $1 ORDER BY id LIMIT 1000)`).
		WithArgs(fixed).
		WillReturnResult(sqlmock.NewResult(0, 0))

	require.NoError(t, repo.BatchDeleteTable(context.Background(), "login_logs", fixed))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBatchDeleteByTypeDuplicatesTypeArgForOuterAndSubquery(t *testing.T) {
	mock, db, fixed := newTestDB(t)
	repo := NewLogRepo(db)

	mock.ExpectExec(`DELETE FROM login_logs WHERE type = $1 AND id IN (SELECT id FROM login_logs WHERE type = $2 AND created_at < $3 ORDER BY id LIMIT 1000)`).
		WithArgs(1, 1, fixed).
		WillReturnResult(sqlmock.NewResult(0, 0))

	require.NoError(t, repo.BatchDeleteByType(context.Background(), "login_logs", 1, fixed))
	require.NoError(t, mock.ExpectationsWereMet())
}
