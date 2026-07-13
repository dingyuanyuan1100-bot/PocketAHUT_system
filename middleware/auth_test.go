package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/domye/campus/config"
	"github.com/domye/campus/pkg/jwt"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/domye/campus/pkg/response"
)

var initConfigOnce sync.Once

func ensureTestConfig(t *testing.T) *config.Config {
	t.Helper()
	initConfigOnce.Do(func() {
		config.SetForTesting(config.Config{
			App: config.AppConfig{ConfigVersion: "test", GinMode: gin.TestMode, Port: 3000, LogDir: "./logs", Debug: true},
			Auth: config.AuthConfig{JWTSecret: "unit-test-secret", AdminSecret: "unit-test-admin"},
			Dorm: config.DormConfig{TaskID: "test-task"},
			Database: config.DatabaseConfig{DSN: "test-dsn", SysPasswordEncryptKey: "test-key"},
			Electricity: config.ElectricityConfig{Username: "test-user", Password: "test-pass"},
			Mail: config.MailConfig{Host: "localhost", Port: 465, Username: "tester", Password: "secret", From: "tester@example.com"},
			EmailVerify: config.EmailVerifyConfig{CodeLength: 6, CodeTTL: 600, SendGap: 60},
		})
	})
	return config.GetConfig()
}

func performAuthRequest(t *testing.T, authHeader string) *httptest.ResponseRecorder {
	t.Helper()
	ensureTestConfig(t)
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(Auth())
	r.GET("/protected", func(c *gin.Context) {
		userID, _ := c.Get(ContextKeyUserID)
		username, _ := c.Get(ContextKeyUsername)
		c.JSON(http.StatusOK, gin.H{
			"user_id":  userID,
			"username": username,
		})
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestAuthRejectsMissingAuthorizationHeader(t *testing.T) {
	w := performAuthRequest(t, "")
	// FailUnauthorized 现在返回 HTTP 401
	require.Equal(t, http.StatusUnauthorized, w.Code)

	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, 401, resp.Code)
	require.Equal(t, "未登录或登录已过期", resp.Message)
}

func TestAuthRejectsMalformedBearerHeader(t *testing.T) {
	w := performAuthRequest(t, "Token abc")
	// FailUnauthorized 现在返回 HTTP 401
	require.Equal(t, http.StatusUnauthorized, w.Code)

	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, 401, resp.Code)
	require.Equal(t, "请求头中 auth 格式错误", resp.Message)
}

func TestAuthRejectsInvalidToken(t *testing.T) {
	w := performAuthRequest(t, "Bearer invalid-token")
	// FailUnauthorized 现在返回 HTTP 401
	require.Equal(t, http.StatusUnauthorized, w.Code)

	var resp response.Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, 401, resp.Code)
	require.Equal(t, "token 无效或已过期", resp.Message)
}

func TestAuthInjectsClaimsIntoContext(t *testing.T) {
	cfg := ensureTestConfig(t)
	token, err := jwt.GenerateToken("42", "alice", cfg.Auth.JWTSecret)
	require.NoError(t, err)

	w := performAuthRequest(t, "Bearer "+token)
	require.Equal(t, http.StatusOK, w.Code)

	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Equal(t, "42", body["user_id"])
	require.Equal(t, "alice", body["username"])
}

func TestGetUserIDHelpers(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	require.Equal(t, "", GetUserID(c))

	id, err := GetUserIDInt(c)
	require.NoError(t, err)
	require.Equal(t, 0, id)

	c.Set(ContextKeyUserID, "123")
	require.Equal(t, "123", GetUserID(c))

	id, err = GetUserIDInt(c)
	require.NoError(t, err)
	require.Equal(t, 123, id)
}

func TestGetUserIDIntReturnsErrorForInvalidValue(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Set(ContextKeyUserID, "not-a-number")

	_, err := GetUserIDInt(c)
	require.Error(t, err)
}
