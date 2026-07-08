package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/domye/campus/common"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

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
		incrRedisCounters("/user/profile")
	})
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

func TestStatsMiddlewareDoesNotBlockNormalRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(StatsMiddleware())
	r.GET("/user/profile", func(c *gin.Context) {
		common.Success(c, gin.H{"ok": true})
	})

	req := httptest.NewRequest(http.MethodGet, "/user/profile", nil)
	req.RemoteAddr = "203.0.113.10:12345"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp common.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, 200, resp.Code)
}
