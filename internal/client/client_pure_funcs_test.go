package client

import (
	"encoding/base64"
	"testing"

	electricityDomain "github.com/domye/campus/internal/electricity/domain"
	"github.com/stretchr/testify/require"
)

func TestBuildEncodedBase64EncodesAccountAndPassword(t *testing.T) {
	got := BuildEncoded("student", "secret")

	require.Equal(t, base64.StdEncoding.EncodeToString([]byte("student"))+"%%%"+base64.StdEncoding.EncodeToString([]byte("secret")), got)
}

func TestCheckUnauthorizedOnlyMatchesHasCodeWithUnauthorizedCode(t *testing.T) {
	require.True(t, checkUnauthorized(electricityDomain.ElectricityBalanceResponse{Code: 10001}))
	require.False(t, checkUnauthorized(electricityDomain.ElectricityBalanceResponse{Code: 0}))
	require.False(t, checkUnauthorized(struct{ Code int }{Code: 10001}))
}
