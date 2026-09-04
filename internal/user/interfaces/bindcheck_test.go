package interfaces

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/domye/campus/middleware"
	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestSysStatus_BindsDocumentedSysCodeQueryKey(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/user/sys/status?sys_code=jwxt", strings.NewReader(""))
	c.Set(middleware.ContextKeyUserID, "1")
	_, sysBindH, _, _, extRepo, _, _ := newTestHandler(t)
	extRepo.onGetByUserID = func(_ context.Context, userID, sysCode string) (*extSysUserDB.SysUser, error) {
		require.Equal(t, "1", userID)
		require.Equal(t, "jwxt", sysCode)
		return &extSysUserDB.SysUser{UserID: userID, SysCode: sysCode}, nil
	}
	sysBindH.SysStatus(c)

	var resp apiResp
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 200, resp.Code)
}
