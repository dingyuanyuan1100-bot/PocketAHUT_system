package user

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

func TestCreateUserBindsColumnsInFieldOrder(t *testing.T) {
	mock, db, fixed := newTestDB(t)
	repo := NewUserRepo(db)

	mock.ExpectQuery(`INSERT INTO "users" ("student_id","username","password","wechat_id","qq_number","email","deleted_at","created_at","last_login_at","id") VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING "id"`).
		WithArgs("2024001", "alice", "hash", nil, nil, "a@b.com", nil, fixed.Unix(), int64(0), 1).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	err := repo.CreateUser(context.Background(), &User{
		ID: 1, StudentID: sp("2024001"), Username: "alice",
		Password: sp("hash"), Email: sp("a@b.com"),
	})
	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUserByUsernameQueriesWithDeletedAtGuard(t *testing.T) {
	mock, db, _ := newTestDB(t)
	repo := NewUserRepo(db)

	mock.ExpectQuery(`SELECT * FROM "users" WHERE username = $1 AND "users"."deleted_at" IS NULL ORDER BY "users"."id" LIMIT $2`).
		WithArgs("alice", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username"}).AddRow(1, "alice"))

	got, err := repo.GetUserByUsername(context.Background(), "alice")
	require.NoError(t, err)
	require.Equal(t, "alice", got.Username)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUsersByIDsSelectsOnlyIDAndUsername(t *testing.T) {
	mock, db, _ := newTestDB(t)
	repo := NewUserRepo(db)

	mock.ExpectQuery(`SELECT "id","username" FROM "users" WHERE id IN ($1,$2) AND "users"."deleted_at" IS NULL`).
		WithArgs(1, 2).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username"}).AddRow(1, "alice").AddRow(2, "bob"))

	got, err := repo.GetUsersByIDs(context.Background(), []int{1, 2})
	require.NoError(t, err)
	require.Len(t, got, 2)
	require.Equal(t, "alice", got[1].Username)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdateUserPasswordBindsValueThenWhereID(t *testing.T) {
	mock, db, _ := newTestDB(t)
	repo := NewUserRepo(db)

	mock.ExpectExec(`UPDATE "users" SET "password"=$1 WHERE id = $2 AND "users"."deleted_at" IS NULL`).
		WithArgs("newhash", 1).
		WillReturnResult(sqlmock.NewResult(0, 1))

	require.NoError(t, repo.UpdateUserPassword(context.Background(), 1, "newhash"))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdateUserPasswordRejectsZeroRowsAffected(t *testing.T) {
	mock, db, _ := newTestDB(t)
	repo := NewUserRepo(db)

	mock.ExpectExec(`UPDATE "users" SET "password"=$1 WHERE id = $2 AND "users"."deleted_at" IS NULL`).
		WithArgs("newhash", 1).
		WillReturnResult(sqlmock.NewResult(0, 0))

	err := repo.UpdateUserPassword(context.Background(), 1, "newhash")
	require.ErrorIs(t, err, dbutil.ErrNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdateUserProfileBindsMapAlphabeticallyThenWhereID(t *testing.T) {
	mock, db, _ := newTestDB(t)
	repo := NewUserRepo(db)

	mock.ExpectExec(`UPDATE "users" SET "email"=$1,"username"=$2 WHERE id = $3 AND "users"."deleted_at" IS NULL`).
		WithArgs("b@c.com", "bob", 1).
		WillReturnResult(sqlmock.NewResult(0, 1))

	require.NoError(t, repo.UpdateUserProfile(context.Background(), 1, map[string]any{
		"username": "bob", "email": "b@c.com",
	}))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCreateUserSessionBindsColumnsInFieldOrder(t *testing.T) {
	mock, db, fixed := newTestDB(t)
	repo := NewUserSessionRepo(db)

	mock.ExpectQuery(`INSERT INTO "user_sessions" ("user_id","refresh_token_hash","expires_at","revoked_at","last_used_at","created_at","updated_at") VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING "id"`).
		WithArgs(1, "abc", fixed, nil, nil, fixed, fixed).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	err := repo.CreateUserSession(context.Background(), &UserSession{
		UserID: 1, RefreshTokenHash: "abc", ExpiresAt: fixed,
	})
	require.NoError(t, err)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestRotateUserSessionBindsUpdatesThenWhereConditions(t *testing.T) {
	mock, db, fixed := newTestDB(t)
	repo := NewUserSessionRepo(db)

	mock.ExpectExec(`UPDATE "user_sessions" SET "expires_at"=$1,"last_used_at"=$2,"refresh_token_hash"=$3,"updated_at"=$4 WHERE id = $5 AND refresh_token_hash = $6 AND revoked_at IS NULL`).
		WithArgs(fixed, fixed, "new", fixed, 5, "old").
		WillReturnResult(sqlmock.NewResult(0, 1))

	require.NoError(t, repo.RotateUserSession(context.Background(), 5, "old", "new", fixed, fixed))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestRevokeUserSessionByHashUpdatesOnlyActiveSession(t *testing.T) {
	mock, db, fixed := newTestDB(t)
	repo := NewUserSessionRepo(db)

	mock.ExpectExec(`UPDATE "user_sessions" SET "revoked_at"=$1,"updated_at"=$2 WHERE refresh_token_hash = $3 AND revoked_at IS NULL`).
		WithArgs(fixed, fixed, "abc").
		WillReturnResult(sqlmock.NewResult(0, 1))

	require.NoError(t, repo.RevokeUserSessionByRefreshTokenHash(context.Background(), "abc", fixed))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestDeleteExpiredUserSessionsDeletesByIDSubqueryBatch(t *testing.T) {
	mock, db, fixed := newTestDB(t)
	repo := NewUserSessionRepo(db)

	mock.ExpectExec("DELETE FROM user_sessions\n\t\tWHERE id IN (\n\t\t\tSELECT id FROM user_sessions\n\t\t\tWHERE expires_at < $1\n\t\t\tORDER BY id\n\t\t\tLIMIT $2\n\t\t)").
		WithArgs(fixed, 1000).
		WillReturnResult(sqlmock.NewResult(0, 2))

	affected, err := repo.DeleteExpiredUserSessions(context.Background(), fixed, 1000)
	require.NoError(t, err)
	require.Equal(t, int64(2), affected)
	require.NoError(t, mock.ExpectationsWereMet())
}

func sp(s string) *string { return &s }
