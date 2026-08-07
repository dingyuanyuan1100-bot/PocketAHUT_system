package user

import (
	"context"
	"testing"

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
