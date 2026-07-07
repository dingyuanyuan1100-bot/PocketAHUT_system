package common

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func newResponseTestContext() (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	return c, w
}

func TestSuccessWritesStandardResponse(t *testing.T) {
	c, w := newResponseTestContext()

	Success(c, gin.H{"id": 42})

	require.Equal(t, http.StatusOK, w.Code)
	var resp Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, 200, resp.Code)
	require.Equal(t, "success", resp.Message)
	require.NotNil(t, resp.Data)
}

func TestFailWritesBusinessErrorWithHTTP200(t *testing.T) {
	c, w := newResponseTestContext()

	Fail(c, 400, "bad request")

	require.Equal(t, http.StatusOK, w.Code)
	var resp Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, 400, resp.Code)
	require.Equal(t, "bad request", resp.Message)
	require.Nil(t, resp.Data)
}

func TestFailUnauthorizedUsesUnauthorizedBusinessCode(t *testing.T) {
	c, w := newResponseTestContext()

	FailUnauthorized(c, "login required")

	// 现在使用 FailWithError，返回正确的 HTTP 401
	require.Equal(t, http.StatusUnauthorized, w.Code)
	var resp Response
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, 401, resp.Code)
	require.Equal(t, "login required", resp.Message)
}
