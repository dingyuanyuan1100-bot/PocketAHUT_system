package application

import (
	"context"
	"errors"
	"testing"

	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
	"github.com/stretchr/testify/require"
)

// TestGetJwxtClassSchedule 课表请求透传（BuildJwxtURL 回归：xskb/xskb_list.do 无前导 / 拼出 /jsxsd/xskb/xskb_list.do）。
func TestGetJwxtClassSchedule(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			require.Equal(t, "xskb/xskb_list.do", path)
			require.Equal(t, "2026-2027-1", params["xnxq01id"])
			require.Equal(t, 1, len(params))
			return []byte("<table>schedule</table>"), "", nil
		},
	}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	svc := newDirectService(g, repo, newStubSysCredRepo(), &stubJwxtCache{})

	body, err := svc.GetJwxtClassSchedule(context.Background(), "u1", JwxtClassScheduleRequest{Semester: "2026-2027-1"})
	require.NoError(t, err)
	require.Equal(t, "<table>schedule</table>", string(body))
}

// TestGetJwxtClassSchedule_UpstreamError 上游错误透传。
func TestGetJwxtClassSchedule_UpstreamError(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			return nil, "", errors.New("upstream down")
		},
	}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	svc := newDirectService(g, repo, newStubSysCredRepo(), &stubJwxtCache{})

	_, err := svc.GetJwxtClassSchedule(context.Background(), "u1", JwxtClassScheduleRequest{})
	require.Error(t, err)
}
