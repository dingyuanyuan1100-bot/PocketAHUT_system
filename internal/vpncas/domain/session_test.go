package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIsVpnLoginPageRequiresExecutionUsernameAndPasswordFields(t *testing.T) {
	loginPage := []byte(`<input name="execution"><input name="username"><input name="password">`)

	require.True(t, IsVpnLoginPage(loginPage))
	require.False(t, IsVpnLoginPage([]byte(`<input name="execution"><input name="username">`)))
	require.False(t, IsVpnLoginPage(nil))
}
