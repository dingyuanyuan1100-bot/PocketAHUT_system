package calendar

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// TestRepoPostgresIntegration 真实 PostgreSQL 集成冒烟：
// 在事务内验证 迁移 + CRUD + 发布排序，最后回滚不留痕。
// 本地运行：$env:CALENDAR_TEST_DSN="postgresql://..." ; go test ./storage/database/calendar/ -run Integration -v
func TestRepoPostgresIntegration(t *testing.T) {
	dsn := os.Getenv("CALENDAR_TEST_DSN")
	if dsn == "" {
		t.Skip("CALENDAR_TEST_DSN 未设置，跳过集成测试")
	}
	ctx := context.Background()

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	tx := db.Begin()
	require.NoError(t, tx.Error)
	defer tx.Rollback()

	// 隔离验证：事务内先删除既有表再重建（回滚后原表/数据自动恢复，不影响共享库）
	require.NoError(t, tx.Exec("DROP TABLE IF EXISTS calendar_events").Error)

	// 迁移
	require.NoError(t, tx.AutoMigrate(&CalendarEvent{}))

	repo := NewRepo(tx)

	// 插入测试数据
	openDay := &CalendarEvent{Title: "新学期开学", StartDate: "2025-08-31", EndDate: "2025-08-31", Status: StatusPublished}
	sports := &CalendarEvent{Title: "校运动会", StartDate: "2025-10-21", EndDate: "2025-10-23", Status: StatusPublished}
	require.NoError(t, repo.Save(ctx, openDay))
	require.NoError(t, repo.Save(ctx, sports))

	// 已发布列表按开始日期升序（8-31 开学在前，10-21 运动会在后）
	published, err := repo.ListPublished(ctx)
	require.NoError(t, err)
	require.Len(t, published, 2)
	require.Equal(t, "2025-08-31", published[0].StartDate)
	require.Equal(t, "2025-10-21", published[1].StartDate)
	require.Equal(t, "校运动会", published[1].Title)

	// 新增草稿 → 公开列表不返回
	draft := &CalendarEvent{Title: "期末复习周", StartDate: "2026-01-05", EndDate: "2026-01-09", Status: "draft"}
	require.NoError(t, repo.Save(ctx, draft))
	require.Greater(t, draft.ID, 0)
	published, err = repo.ListPublished(ctx)
	require.NoError(t, err)
	require.Len(t, published, 2)

	// 更新
	draft.Title = "期末复习周（更新）"
	require.NoError(t, repo.Save(ctx, draft))
	got, err := repo.Get(ctx, draft.ID)
	require.NoError(t, err)
	require.Equal(t, "期末复习周（更新）", got.Title)

	// 删除
	require.NoError(t, repo.Delete(ctx, draft.ID))
	_, err = repo.Get(ctx, draft.ID)
	require.Error(t, err)
}
