package client

import (
	"encoding/base64"
	"strings"
	"testing"

	electricityDomain "github.com/domye/campus/internal/electricity/domain"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/stretchr/testify/require"
)

func TestVpnCasBuildVPNURLAddsLeadingSlashAndUsesKnownMapping(t *testing.T) {
	c := &VpnCasClient{}

	got, err := c.BuildVPNURL("jwxt", "jsxsd/xk/LoginToXk")

	require.NoError(t, err)
	info := vpncasDomain.VpnHashMapping["jwxt"]
	require.Equal(t, VpnCasBaseURL+"/"+info.Protocol+"/"+info.Hash+"/jsxsd/xk/LoginToXk", got)
}

func TestVpnCasBuildVPNURLRejectsUnknownSystem(t *testing.T) {
	c := &VpnCasClient{}

	got, err := c.BuildVPNURL("missing", "/path")

	require.Error(t, err)
	require.Empty(t, got)
}

func TestBuildEncodedBase64EncodesAccountAndPassword(t *testing.T) {
	got := BuildEncoded("student", "secret")

	require.Equal(t, base64.StdEncoding.EncodeToString([]byte("student"))+"%%%"+base64.StdEncoding.EncodeToString([]byte("secret")), got)
}

func TestCheckUnauthorizedOnlyMatchesHasCodeWithUnauthorizedCode(t *testing.T) {
	require.True(t, checkUnauthorized(electricityDomain.ElectricityBalanceResponse{Code: 10001}))
	require.False(t, checkUnauthorized(electricityDomain.ElectricityBalanceResponse{Code: 0}))
	require.False(t, checkUnauthorized(struct{ Code int }{Code: 10001}))
}

func TestEncryptElectricityPasswordReturnsBase64Ciphertext(t *testing.T) {
	got, err := encryptElectricityPassword("plain-password")

	require.NoError(t, err)
	require.NotEmpty(t, got)
	require.NotContains(t, got, "plain-password")
	raw, err := base64.StdEncoding.DecodeString(got)
	require.NoError(t, err)
	require.NotEmpty(t, raw)
	require.False(t, strings.Contains(string(raw), "plain-password"))
}
