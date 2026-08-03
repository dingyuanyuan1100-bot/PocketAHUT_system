package parser

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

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
	got := CookieMap([]*http.Cookie{
		{Name: "JSESSIONID", Value: "session"},
		{Name: "wengine_vpn_ticket", Value: "ticket"},
	})

	require.Equal(t, map[string]string{
		"JSESSIONID":         "session",
		"wengine_vpn_ticket": "ticket",
	}, got)
	require.Empty(t, CookieMap(nil))
}

func TestParseLoginErrorSupportsCommonErrorContainers(t *testing.T) {
	require.Equal(t, "invalid password", ParseLoginError([]byte(`<div class="errors">invalid password</div>`)))
	require.Equal(t, "login failed", ParseLoginError([]byte(`<span id="msg">login failed</span>`)))
	require.Empty(t, ParseLoginError([]byte(`<html></html>`)))
}

func TestParseLoginErrorPrefersJsErrorsArrayOverHtml(t *testing.T) {
	body := []byte(`<html><body><div class="errors">html error</div><script>errors = ["js error"]</script></body></html>`)

	require.Equal(t, "js error", ParseLoginError(body))
}

func TestParseLoginErrorIgnoresPlainBoldText(t *testing.T) {
	require.Empty(t, ParseLoginError([]byte(`<b>Welcome</b>`)))
	require.Equal(t, "账号或密码错误", ParseLoginError([]byte(`<b>账号或密码错误</b>`)))
}

func TestParseExecutionTokenFindsHiddenInputByAttribute(t *testing.T) {
	token, err := ParseExecutionToken([]byte(`<html><body><form><input type="hidden" name="execution" value="e1s2t3"/></form></body></html>`))

	require.NoError(t, err)
	require.Equal(t, "e1s2t3", token)
}

func TestParseExecutionTokenReturnsErrorWhenMissing(t *testing.T) {
	_, err := ParseExecutionToken([]byte(`<html><body><input name="username"/></body></html>`))

	require.Error(t, err)
}

func TestIsCaptchaVisibleRequiresVisibleCaptchaArea(t *testing.T) {
	visible := []byte(`<html><body><div id="captchaDiv"><img src="/captcha.png"/></div><input name="captcha"/></body></html>`)
	hidden := []byte(`<html><body><div id="captchaDiv" style="display: none"><img src="/captcha.png"/></div><input name="captcha"/></body></html>`)
	noImage := []byte(`<html><body><div id="captchaDiv"></div><input name="captcha"/></body></html>`)
	noInput := []byte(`<html><body><div id="captchaDiv"><img src="/captcha.png"/></div></body></html>`)

	require.True(t, IsCaptchaVisible(visible))
	require.False(t, IsCaptchaVisible(hidden))
	require.False(t, IsCaptchaVisible(noImage))
	require.False(t, IsCaptchaVisible(noInput))
}
