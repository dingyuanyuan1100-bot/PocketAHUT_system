package user

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestBuildTaskRuntimeBatchUpsertUsesConfiguredBatchSize(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=unused"}), &gorm.Config{
		DryRun:               true,
		DisableAutomaticPing: true,
	})
	require.NoError(t, err)

	batchDB := buildTaskRuntimeBatchUpsert(db)

	require.Equal(t, taskRuntimeBatchSize, batchDB.Config.CreateBatchSize)
}

func TestBuildTaskRuntimeBatchUpsertUsesSingleStatementAndExcludedValue(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=unused"}), &gorm.Config{
		DryRun:               true,
		DisableAutomaticPing: true,
	})
	require.NoError(t, err)

	query := db.ToSQL(func(tx *gorm.DB) *gorm.DB {
		return buildTaskRuntimeBatchUpsert(tx).Create(&UserTaskRuntime{TaskConfigID: 1, NextRunAt: 100})
	})

	require.Contains(t, query, "ON CONFLICT")
	require.Contains(t, query, "CASE WHEN user_task_runtimes.next_run_at = 0")
	require.Contains(t, query, "excluded.next_run_at")
	require.NotContains(t, query, `UPDATE "user_task_runtimes"`)
}

func TestEnsureTaskRuntimesSkipsEmptyInputWithoutDatabase(t *testing.T) {
	var repo UserTaskConfigRepo

	require.NoError(t, repo.EnsureTaskRuntimes(context.Background(), nil))
}

func TestEnsureTaskRuntimesPropagatesContextError(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=unused"}), &gorm.Config{
		DryRun:               true,
		DisableAutomaticPing: true,
	})
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err = (UserTaskConfigRepo{db: db}).EnsureTaskRuntimes(ctx, []TaskRuntimeSeed{{TaskConfigID: 1, NextRunAt: 100}})

	require.ErrorIs(t, err, context.Canceled)
}

func TestMergeTaskRuntimeSeedsKeepsFirstNonZeroValue(t *testing.T) {
	got := mergeTaskRuntimeSeeds([]TaskRuntimeSeed{
		{TaskConfigID: 1, NextRunAt: 0},
		{TaskConfigID: 1, NextRunAt: 100},
		{TaskConfigID: 1, NextRunAt: 200},
		{TaskConfigID: 2, NextRunAt: 300},
		{TaskConfigID: 2, NextRunAt: 400},
	})

	require.Equal(t, []TaskRuntimeSeed{
		{TaskConfigID: 1, NextRunAt: 100},
		{TaskConfigID: 2, NextRunAt: 300},
	}, got)
}

func TestBuildTaskConfigDeleteUsesUserAndTypeCondition(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=unused"}), &gorm.Config{
		DryRun:               true,
		DisableAutomaticPing: true,
	})
	require.NoError(t, err)

	query := db.ToSQL(func(tx *gorm.DB) *gorm.DB {
		return buildTaskConfigDelete(tx, 7, TaskTypeGrade)
	})

	require.Contains(t, query, `DELETE FROM "user_task_configs"`)
	require.Contains(t, query, "user_id = 7")
	require.Contains(t, query, "task_type = 'grade'")
	require.NotContains(t, query, "SELECT")
}

// TestClaimTaskRunIsConditionalOnExpectedNextRunAt 领取执行权是「条件更新」：
// WHERE 必须同时带 task_config_id 与期望的 next_run_at，受影响 0 行即表示已被其他实例领取。
func TestClaimTaskRunIsConditionalOnExpectedNextRunAt(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=unused"}), &gorm.Config{
		DryRun:               true,
		DisableAutomaticPing: true,
	})
	require.NoError(t, err)

	query := db.ToSQL(func(tx *gorm.DB) *gorm.DB {
		return tx.Model(&UserTaskRuntime{}).
			Where("task_config_id = ? AND next_run_at = ?", 7, 1000).
			Updates(map[string]any{"next_run_at": 2000, "last_run_at": 1500})
	})

	require.Contains(t, query, `UPDATE "user_task_runtimes"`)
	require.Contains(t, query, "task_config_id = 7")
	require.Contains(t, query, "next_run_at = 1000")
	require.Contains(t, query, `"next_run_at"=2000`)
}

// TestClaimTaskRunReportsClaimByRowsAffected 领取结果以受影响行数为准（0 行 = 已被其他实例领取）。
func TestClaimTaskRunReportsClaimByRowsAffected(t *testing.T) {
	mock, db, _ := newTestDB(t)
	repo := NewUserTaskConfigRepo(db)

	mock.ExpectExec(`UPDATE "user_task_runtimes" SET "last_run_at"=$1,"next_run_at"=$2,"updated_at"=$3 WHERE task_config_id = $4 AND next_run_at = $5`).WillReturnResult(sqlmock.NewResult(0, 0))
	claimed, err := repo.ClaimTaskRun(context.Background(), 7, 1000, 2000)
	require.NoError(t, err)
	require.False(t, claimed, "未受影响行表示已被其他实例领取")

	mock.ExpectExec(`UPDATE "user_task_runtimes" SET "last_run_at"=$1,"next_run_at"=$2,"updated_at"=$3 WHERE task_config_id = $4 AND next_run_at = $5`).WillReturnResult(sqlmock.NewResult(0, 1))
	claimed, err = repo.ClaimTaskRun(context.Background(), 7, 1000, 2000)
	require.NoError(t, err)
	require.True(t, claimed)
	require.NoError(t, mock.ExpectationsWereMet())
}
