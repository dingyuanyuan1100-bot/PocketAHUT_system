package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/domye/campus/common"
	"github.com/domye/campus/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestBodyWriterCapturesAndForwardsResponseBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	bw := &bodyWriter{ResponseWriter: c.Writer}

	n, err := bw.Write([]byte("response body"))

	require.NoError(t, err)
	require.Equal(t, len("response body"), n)
	require.Equal(t, "response body", bw.body.String())
	require.Equal(t, "response body", w.Body.String())
}

func TestIncrRedisCountersReturnsWhenRedisIsDisabled(t *testing.T) {
	originalRDB := common.RDB
	originalEnabled := common.RedisEnabled
	t.Cleanup(func() {
		common.RDB = originalRDB
		common.RedisEnabled = originalEnabled
	})

	common.RDB = nil
	common.RedisEnabled = false

	require.NotPanics(t, func() {
		incrRedisCounters("42", "203.0.113.10", "/user/profile")
	})
}

func TestStatsMiddlewareSkipsLocalTrafficWithoutChangingResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(StatsMiddleware())
	r.GET("/user/profile", func(c *gin.Context) {
		common.Success(c, gin.H{"ok": true})
	})

	req := httptest.NewRequest(http.MethodGet, "/user/profile", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp common.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, 200, resp.Code)
}

func TestStatsMiddlewareSkipsManagementPaths(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(StatsMiddleware())
	r.GET("/docs/openapi", func(c *gin.Context) {
		common.Success(c, gin.H{"ok": true})
	})

	req := httptest.NewRequest(http.MethodGet, "/docs/openapi", nil)
	req.RemoteAddr = "203.0.113.10:12345"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp common.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, 200, resp.Code)
}

func TestPathToOpTypeMapsKnownPrefixes(t *testing.T) {
	tests := []struct {
		name string
		path string
		want service.OpType
	}{
		{name: "user", path: "/user/profile", want: service.OpTypeUser},
		{name: "dorm", path: "/dorm/score", want: service.OpTypeDorm},
		{name: "jwxt", path: "/jwxt/schedule", want: service.OpTypeJwxt},
		{name: "vpn", path: "/vpn/login", want: service.OpTypeVpnCas},
		{name: "vpncas", path: "/vpncas/login", want: service.OpTypeVpnCas},
		{name: "electricity", path: "/electricity/balance", want: service.OpTypeElectricity},
		{name: "classroom", path: "/classroom/free", want: service.OpTypeClassroom},
		{name: "laundry", path: "/laundry/orders", want: service.OpTypeLaundry},
		{name: "news", path: "/news/list", want: service.OpTypeNews},
		{name: "unknown defaults to user", path: "/unknown", want: service.OpTypeUser},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, pathToOpType(tt.path))
		})
	}
}

func TestPathToActionUsesMethodAndLastTwoPathSegments(t *testing.T) {
	require.Equal(t, "GET_user_profile", pathToAction(http.MethodGet, "/user/profile"))
	require.Equal(t, "POST_orders_create", pathToAction(http.MethodPost, "/laundry/orders/create/"))
	require.Equal(t, "DELETE_/user", pathToAction(http.MethodDelete, "/user"))
}

func TestParseResponseTreatsEmptyInvalidAndSuccessBodiesAsSuccess(t *testing.T) {
	success, message := parseResponse(nil)
	require.Equal(t, 1, success)
	require.Empty(t, message)

	success, message = parseResponse([]byte("not-json"))
	require.Equal(t, 1, success)
	require.Empty(t, message)

	successBody, err := json.Marshal(common.Response{Code: 200, Message: "success"})
	require.NoError(t, err)
	success, message = parseResponse(successBody)
	require.Equal(t, 1, success)
	require.Empty(t, message)
}

func TestParseResponseReturnsFailureMessageForBusinessError(t *testing.T) {
	body, err := json.Marshal(common.Response{Code: 500, Message: "failed"})
	require.NoError(t, err)

	success, message := parseResponse(body)

	require.Equal(t, 0, success)
	require.Equal(t, "failed", message)
}
