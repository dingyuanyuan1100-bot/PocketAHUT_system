package ext_sys_user

import (
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestBuildSysUserUpsertUsesSinglePostgresStatement(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=unused"}), &gorm.Config{
		DryRun:               true,
		DisableAutomaticPing: true,
	})
	require.NoError(t, err)

	query := db.ToSQL(func(tx *gorm.DB) *gorm.DB {
		return buildSysUserUpsert(tx, SysUser{
			UserID:   "user-1",
			SysCode:  "jwxt",
			Username: "account",
			Password: "password",
		})
	})

	require.Contains(t, query, `ON CONFLICT ("user_id","sys_code")`)
	require.Contains(t, query, `DO UPDATE SET "username"="excluded"."username"`)
	require.Contains(t, query, `"password"="excluded"."password"`)
	require.NotContains(t, query, "UPDATE \"sys_users\"")
}
