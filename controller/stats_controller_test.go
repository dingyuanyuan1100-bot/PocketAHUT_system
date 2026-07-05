package controller

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func newStatsQueryContext(rawQuery string) *gin.Context {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	target := "/admin/stats"
	if rawQuery != "" {
		target += "?" + rawQuery
	}
	c.Request = httptest.NewRequest(http.MethodGet, target, nil)
	return c
}

func TestGetPageUsesDefaultForMissingInvalidAndNonPositiveValues(t *testing.T) {
	require.Equal(t, 1, getPage(newStatsQueryContext("")))
	require.Equal(t, 1, getPage(newStatsQueryContext("page=abc")))
	require.Equal(t, 1, getPage(newStatsQueryContext("page=0")))
	require.Equal(t, 1, getPage(newStatsQueryContext("page=-1")))
}

func TestGetPageAcceptsPositiveInteger(t *testing.T) {
	require.Equal(t, 3, getPage(newStatsQueryContext("page=3")))
	require.Equal(t, 12, getPage(newStatsQueryContext("page=0012")))
}

func TestGetSizeUsesDefaultForMissingInvalidNonPositiveAndOversizedValues(t *testing.T) {
	require.Equal(t, 20, getSize(newStatsQueryContext("")))
	require.Equal(t, 20, getSize(newStatsQueryContext("size=abc")))
	require.Equal(t, 20, getSize(newStatsQueryContext("size=0")))
	require.Equal(t, 20, getSize(newStatsQueryContext("size=-1")))
	require.Equal(t, 20, getSize(newStatsQueryContext("size=501")))
}

func TestGetSizeAcceptsValuesWithinLimit(t *testing.T) {
	require.Equal(t, 50, getSize(newStatsQueryContext("size=50")))
	require.Equal(t, 500, getSize(newStatsQueryContext("size=500")))
}

func TestParseIntQueryReturnsZeroForEmptyAndInvalidValues(t *testing.T) {
	require.Equal(t, 0, parseIntQuery(""))
	require.Equal(t, 0, parseIntQuery("abc"))
	require.Equal(t, 0, parseIntQuery("-1"))
}

func TestParseIntAndParseIntQueryParseDigits(t *testing.T) {
	require.Equal(t, 42, parseIntQuery("42"))

	n, err := parseInt("0012")
	require.NoError(t, err)
	require.Equal(t, 12, n)

	n, err = parseInt("")
	require.NoError(t, err)
	require.Equal(t, 0, n)

	_, err = parseInt("12a")
	require.ErrorContains(t, err, "invalid int")
}
