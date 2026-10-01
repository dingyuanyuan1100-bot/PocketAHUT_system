package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func performAdminAuthRequest(t *testing.T, authHeader string) *httptest.ResponseRecorder {
	t.Helper()
	ensureTestConfig(t)
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(AdminAuth())
	r.GET("/admin/protected", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	req := httptest.NewRequest(http.MethodGet, "/admin/protected", nil)
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestAdminAuthRejectsMissingAuthorizationHeader(t *testing.T) {
	w := performAdminAuthRequest(t, "")
	// FailUnauthorized 现在返回 HTTP 401
	require.Equal(t, http.StatusUnauthorized, w.Code)

	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, 401, resp.Code)
}

func TestAdminAuthRejectsMalformedBearerHeader(t *testing.T) {
	w := performAdminAuthRequest(t, "Token unit-test-admin")
	// FailUnauthorized 现在返回 HTTP 401
	require.Equal(t, http.StatusUnauthorized, w.Code)

	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, 401, resp.Code)
}

func TestAdminAuthRejectsInvalidSecret(t *testing.T) {
	w := performAdminAuthRequest(t, "Bearer wrong-secret")
	// FailUnauthorized 现在返回 HTTP 401
	require.Equal(t, http.StatusUnauthorized, w.Code)

	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, 401, resp.Code)
}

func TestAdminAuthAllowsConfiguredSecret(t *testing.T) {
	w := performAdminAuthRequest(t, "Bearer unit-test-admin")
	require.Equal(t, http.StatusOK, w.Code)

	var body map[string]bool
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.True(t, body["ok"])
}

// TestAdminAuthRejectsSameLengthSecret 与正确密钥等长的错误值也必须拒绝（定长比较的边界）。
func TestAdminAuthRejectsSameLengthSecret(t *testing.T) {
	// 正确密钥 unit-test-admin 共 15 字节，此处只改动最后一个字符。
	w := performAdminAuthRequest(t, "Bearer unit-test-admiX")
	require.Equal(t, http.StatusUnauthorized, w.Code)
}
