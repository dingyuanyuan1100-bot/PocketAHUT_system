package dbutil

import (
	"errors"
	"fmt"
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

// TestIsNotFound 业务层判定「记录不存在」只认 FirstRecord 的契约哨兵。
// 裸 gorm.ErrRecordNotFound 刻意不命中：ORM 错误不得冒充业务语义，
// 否则真实查询故障会被上层当作 404。
func TestIsNotFound(t *testing.T) {
	require.True(t, IsNotFound(ErrNotFound), "FirstRecord 哨兵应命中")
	require.True(t, IsNotFound(fmt.Errorf("查询用户失败: %w", ErrNotFound)), "包装后应命中")
	require.False(t, IsNotFound(gorm.ErrRecordNotFound), "裸 ORM 哨兵不属于本契约")
	require.False(t, IsNotFound(nil))
	require.False(t, IsNotFound(errors.New("connection refused")))
}

// TestErrNotFoundIsOrmFree 确保哨兵不再包装 ORM 错误，避免上层又反向依赖 gorm 语义。
func TestErrNotFoundIsOrmFree(t *testing.T) {
	require.NotErrorIs(t, ErrNotFound, gorm.ErrRecordNotFound)
}

// TestIsDuplicateKey 唯一约束冲突判定：ORM 哨兵与驱动文案都识别。
func TestIsDuplicateKey(t *testing.T) {
	require.True(t, IsDuplicateKey(gorm.ErrDuplicatedKey))
	require.True(t, IsDuplicateKey(errors.New(`ERROR: duplicate key value violates unique constraint "users_username_key" (SQLSTATE 23505)`)))
	require.True(t, IsDuplicateKey(errors.New("Error 1062: Duplicate entry 'a' for key 'username'")))
	require.False(t, IsDuplicateKey(nil))
	require.False(t, IsDuplicateKey(errors.New("connection refused")))
}
