package service

import (
	"net/url"
	"testing"
	"time"

	campusclient "github.com/domye/campus/client"
	"github.com/domye/campus/types"
	"github.com/stretchr/testify/require"
)

func TestBuildJwxtVPNURLNormalizesPathAndEncodesQuery(t *testing.T) {
	got := buildJwxtVPNURL("kscj/cjcx_list", map[string]string{
		"kksj": "2025-2026-1",
		"kcmc": "data structure",
	})

	parsed, err := url.Parse(got)
	require.NoError(t, err)

	info := types.VpnHashMapping["jwxt"]
	require.Equal(t, campusclient.VpnCasBaseURL, parsed.Scheme+"://"+parsed.Host)
	require.Equal(t, "/"+info.Protocol+"/"+info.Hash+"/jsxsd/kscj/cjcx_list", parsed.Path)
	require.Equal(t, "2025-2026-1", parsed.Query().Get("kksj"))
	require.Equal(t, "data structure", parsed.Query().Get("kcmc"))
}

func TestBuildJwxtVPNURLDoesNotDuplicateJwxtPrefix(t *testing.T) {
	got := buildJwxtVPNURL("/jsxsd/xk/LoginToXk", nil)

	info := types.VpnHashMapping["jwxt"]
	require.Equal(t, campusclient.VpnCasBaseURL+"/"+info.Protocol+"/"+info.Hash+"/jsxsd/xk/LoginToXk", got)
}

func TestMergeCookieMapsKeepsLaterValues(t *testing.T) {
	got := mergeCookieMaps(
		map[string]string{"JSESSIONID": "old", "a": "1"},
		nil,
		map[string]string{"JSESSIONID": "new", "b": "2"},
	)

	require.Equal(t, map[string]string{
		"JSESSIONID": "new",
		"a":          "1",
		"b":          "2",
	}, got)
}

func TestClientIsSessionExpiredRecognizesLoginMarkers(t *testing.T) {
	require.True(t, clientIsSessionExpired([]byte(`<html><title>login</title><a href="LoginToXk"></a></html>`)))
	require.False(t, clientIsSessionExpired([]byte(`<html><title>main</title></html>`)))
	require.False(t, clientIsSessionExpired(nil))
}

func TestParseExamTimeUsesLeadingMinuteTimestamp(t *testing.T) {
	got, err := parseExamTime("2026-01-02 08:30-10:00 room 101")

	require.NoError(t, err)
	require.Equal(t, time.Date(2026, time.January, 2, 8, 30, 0, 0, time.UTC), got)

	_, err = parseExamTime("bad")
	require.Error(t, err)
}

func TestFilterItemsCombinesExactAndCaseInsensitiveNameFilters(t *testing.T) {
	items := []types.JwxtTrainingPlanItem{
		{CourseSystem: "general", CourseAttr: "required", CourseName: "Data Structure", Semester: "1"},
		{CourseSystem: "general", CourseAttr: "optional", CourseName: "Linear Algebra", Semester: "1"},
		{CourseSystem: "major", CourseAttr: "required", CourseName: "Data Mining", Semester: "2"},
	}

	got := filterItems(items, types.JwxtTrainingPlanFilter{
		CourseSystem: "general",
		CourseAttr:   "required",
		CourseName:   "data",
		Semester:     "1",
	})

	require.Equal(t, []types.JwxtTrainingPlanItem{items[0]}, got)
	require.Equal(t, items, filterItems(items, types.JwxtTrainingPlanFilter{}))
}

func TestGenerateStuTaskIDIsStableForSameInputs(t *testing.T) {
	first := generateStuTaskId("31.1", "118.2", "20.0", "2026-07-06", "task-1")
	second := generateStuTaskId("31.1", "118.2", "20.0", "2026-07-06", "task-1")
	changed := generateStuTaskId("31.1", "118.2", "21.0", "2026-07-06", "task-1")

	require.Equal(t, first, second)
	require.NotEqual(t, first, changed)
	require.Len(t, first, 32)
}

func TestEncryptSysPasswordRoundTripWithConfiguredKey(t *testing.T) {
	ensureServiceTestConfig(t)

	encrypted, err := encryptSysPassword("sys-secret")
	require.NoError(t, err)
	require.NotEqual(t, "sys-secret", encrypted)

	decrypted, err := decryptSysPassword(encrypted)
	require.NoError(t, err)
	require.Equal(t, "sys-secret", decrypted)
}
