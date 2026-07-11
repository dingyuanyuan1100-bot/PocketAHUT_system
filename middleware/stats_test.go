package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/domye/campus/pkg/response"
	"github.com/domye/campus/storage/redis/stats"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestStatsIncrCountersDoesNotPanicWhenRedisIsDisabled(t *testing.T) {
	require.NotPanics(t, func() {
		stats.IncrCounters(context.Background(), "/user/profile", time.Now())
	})
}

func TestStatsMiddlewareSkipsManagementPaths(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(StatsMiddleware())
	r.GET("/docs/openapi", func(c *gin.Context) {
		response.Success(c, gin.H{"ok": true})
	})

	req := httptest.NewRequest(http.MethodGet, "/docs/openapi", nil)
	req.RemoteAddr = "203.0.113.10:12345"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, 200, resp.Code)
}

func TestStatsMiddlewareDoesNotBlockNormalRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(StatsMiddleware())
	r.GET("/user/profile", func(c *gin.Context) {
		response.Success(c, gin.H{"ok": true})
	})

	req := httptest.NewRequest(http.MethodGet, "/user/profile", nil)
	req.RemoteAddr = "203.0.113.10:12345"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, 200, resp.Code)
}
