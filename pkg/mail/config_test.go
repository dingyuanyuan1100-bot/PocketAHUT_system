package mail

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadConfigAppliesAccountDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mail.toml")
	data := `
[[accounts]]
name = "primary"
host = "smtp.example.com"
username = "user"
password = "secret"
from = "noreply@example.com"
`
	require.NoError(t, os.WriteFile(path, []byte(data), 0o600))

	cfg, err := LoadConfig(path)

	require.NoError(t, err)
	require.Len(t, cfg.Accounts, 1)
	account := cfg.Accounts[0]
	require.Equal(t, "primary", account.Name)
	require.Equal(t, 1, account.Weight)
	require.Equal(t, 465, account.Port)
	require.Equal(t, 10, account.Timeout)
}

func TestLoadConfigRejectsMissingRequiredAccountFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mail.toml")
	data := `
[[accounts]]
name = "broken"
host = "smtp.example.com"
port = 465
username = "user"
password = "secret"
`
	require.NoError(t, os.WriteFile(path, []byte(data), 0o600))

	cfg, err := LoadConfig(path)

	require.Nil(t, cfg)
	require.Error(t, err)
}

func TestValidateConfigRequiresAtLeastOneAccount(t *testing.T) {
	err := validateConfig(&Config{})

	require.Error(t, err)
}
