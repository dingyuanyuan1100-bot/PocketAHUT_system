package interfaces

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// TestSysStatus_DocumentedKeyNotBound 记录查询绑定键差异：
// CheckBindStatusRequest 仅声明 json 标签（sys_code），gin 查询绑定按字段名 SysCode 匹配，
// 文档中的 sys_code 查询参数实际不生效（返回 400 INVALID_PARAM）。
// 该行为未修改（C3 只加测试）；若后续补充 form 标签可同步更新本用例。
func TestSysStatus_DocumentedKeyNotBound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/user/sys/status?sys_code=jwxt", strings.NewReader(""))
	c.Set(middleware.ContextKeyUserID, "1")
	_, sysBindH, _, _, _, _, _ := newTestHandler(t)
	sysBindH.SysStatus(c)

	var resp apiResp
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "INVALID_PARAM", resp.ErrorCode)
}
