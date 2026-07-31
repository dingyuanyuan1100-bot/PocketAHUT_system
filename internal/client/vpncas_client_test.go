package client

import (
	"encoding/base64"
	"net/http"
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

func TestHasVpnTicketChecksCookieNames(t *testing.T) {
	require.True(t, HasVpnTicket(map[string]string{
		"wengine_vpn_ticket_webvpn": "ticket",
	}))
	require.False(t, HasVpnTicket(map[string]string{
		"JSESSIONID": "session",
	}))
	require.False(t, HasVpnTicket(nil))
}

func TestIsVpnLoginPageRequiresExecutionUsernameAndPasswordFields(t *testing.T) {
	loginPage := []byte(`<input name="execution"><input name="username"><input name="password">`)

	require.True(t, IsVpnLoginPage(loginPage))
	require.False(t, IsVpnLoginPage([]byte(`<input name="execution"><input name="username">`)))
	require.False(t, IsVpnLoginPage(nil))
}

func TestParseCookieSyncResponseTrimsPartsAndIgnoresInvalidSegments(t *testing.T) {
	got := ParseCookieSyncResponse([]byte(` JSESSIONID = abc ; invalid ; SERVERID_jwxt=node1 ; empty= `))

	require.Equal(t, map[string]string{
		"JSESSIONID":    "abc",
		"SERVERID_jwxt": "node1",
		"empty":         "",
	}, got)
	require.Empty(t, ParseCookieSyncResponse(nil))
}

func TestCookieMapUsesCookieNamesAsKeys(t *testing.T) {
	got := cookieMap([]*http.Cookie{
		{Name: "JSESSIONID", Value: "session"},
		{Name: "wengine_vpn_ticket", Value: "ticket"},
	})

	require.Equal(t, map[string]string{
		"JSESSIONID":         "session",
		"wengine_vpn_ticket": "ticket",
	}, got)
	require.Empty(t, cookieMap(nil))
}

func TestExtractLoginErrorSupportsCommonErrorContainers(t *testing.T) {
	require.Equal(t, "invalid password", extractLoginError([]byte(`<div class="errors">invalid password</div>`)))
	require.Equal(t, "login failed", extractLoginError([]byte(`<span id="msg">login failed</span>`)))
	require.Empty(t, extractLoginError([]byte(`<html></html>`)))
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
