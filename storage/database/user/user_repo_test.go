package user

import (
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestBuildUsersByIDsQuerySelectsOnlyRequiredColumns(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=unused"}), &gorm.Config{
		DryRun:               true,
		DisableAutomaticPing: true,
	})
	require.NoError(t, err)

	query := db.ToSQL(func(tx *gorm.DB) *gorm.DB {
		var users []User
		return buildUsersByIDsQuery(tx, []int{1, 2}).Find(&users)
	})

	require.Contains(t, query, `SELECT "id","username" FROM "users"`)
	require.Contains(t, query, `id IN (1,2)`)
	require.NotContains(t, query, `"password"`)
	require.NotContains(t, query, `"email"`)
}
