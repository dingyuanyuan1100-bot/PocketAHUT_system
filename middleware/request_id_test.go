package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/domye/campus/pkg/constants"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestRequestIdInjectsGeneratedIDIntoHeaderAndContexts(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(RequestID())
	r.GET("/request-id", func(c *gin.Context) {
		id, exists := c.Get(constants.RequestIDKey)
		require.True(t, exists)
		c.JSON(http.StatusOK, gin.H{
			"gin_context_id":     id,
			"request_context_id": c.Request.Context().Value(constants.RequestIDContextKey),
		})
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/request-id", nil)
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	headerID := w.Header().Get(constants.RequestIDKey)
	require.NotEmpty(t, headerID)

	var body map[string]string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Equal(t, headerID, body["gin_context_id"])
	require.Equal(t, headerID, body["request_context_id"])
}
