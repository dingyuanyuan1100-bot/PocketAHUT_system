package response

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/domye/campus/pkg/operationoutcome"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func newTestContext(t *testing.T) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/test", nil)
	return c, rec
}

func decodeTestResponse(t *testing.T, rec *httptest.ResponseRecorder) Response {
	t.Helper()
	var resp Response
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	return resp
}

func TestFailUpstreamPreservesRawEffectUnknown(t *testing.T) {
	c, rec := newTestContext(t)
	FailUpstream(c, operationoutcome.MarkEffectUnknown(errors.New("response lost after dispatch")), "上游请求失败")

	require.Equal(t, http.StatusBadGateway, rec.Code)
	resp := decodeTestResponse(t, rec)
	require.Equal(t, "UPSTREAM_EFFECT_UNKNOWN", resp.ErrorCode)
	require.Contains(t, resp.Message, "勿直接重复提交")
}

func TestFailUpstreamKeepsOrdinaryRawFailureOrdinary(t *testing.T) {
	c, rec := newTestContext(t)
	FailUpstream(c, errors.New("provider unavailable"), "上游请求失败")

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	resp := decodeTestResponse(t, rec)
	require.Equal(t, "UPSTREAM_ERROR", resp.ErrorCode)
	require.Equal(t, "上游请求失败", resp.Message)
}
