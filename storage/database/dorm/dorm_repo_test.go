package dorm

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestBuildDormBindingUpsertIsSafeForConcurrentSQLGeneration(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=unused"}), &gorm.Config{
		DryRun:               true,
		DisableAutomaticPing: true,
	})
	require.NoError(t, err)

	const workers = 8
	queries := make(chan string, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(userID int) {
			defer wg.Done()
			queries <- db.ToSQL(func(tx *gorm.DB) *gorm.DB {
				return buildDormBindingUpsert(tx, DormBinding{UserID: userID})
			})
		}(i + 1)
	}
	wg.Wait()
	close(queries)

	for query := range queries {
		require.Contains(t, query, "ON CONFLICT")
	}
}

func TestBuildDormBindingUpsertUsesSinglePostgresStatement(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=unused"}), &gorm.Config{
		DryRun:               true,
		DisableAutomaticPing: true,
	})
	require.NoError(t, err)

	query := db.ToSQL(func(tx *gorm.DB) *gorm.DB {
		return buildDormBindingUpsert(tx, DormBinding{
			UserID: 1,
			Xiaoqu: "OldS",
			LdID:   "A1",
			RoomNo: "101",
		})
	})

	require.Contains(t, query, `ON CONFLICT ("user_id")`)
	require.Contains(t, query, `DO UPDATE SET "xiaoqu"="excluded"."xiaoqu"`)
	require.Contains(t, query, `"ld_id"="excluded"."ld_id"`)
	require.Contains(t, query, `"room_no"="excluded"."room_no"`)
	require.Contains(t, query, `"updated_at"="excluded"."updated_at"`)
	require.NotContains(t, query, `UPDATE "dorm_bindings"`)
}
