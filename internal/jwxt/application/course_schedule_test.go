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

// TestGetJwxtClassScheduleQuery 班级课表请求透传。
func TestGetJwxtClassScheduleQuery(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			require.Equal(t, "POST", method)
			require.Equal(t, "kbcx/kbxx_xzb_ifr", path)
			require.Equal(t, "2024-2025-1", params["xnxqh"])
			require.Equal(t, "9697EC28830EB8C8E0531583640A461C", params["kbjcmsid"])
			require.Equal(t, "10", params["skyx"])
			require.Equal(t, "2024", params["sknj"])
			require.Equal(t, "1004", params["skzy"])
			require.Equal(t, "242", params["skbj"])
			return []byte("<table>class schedule</table>"), "", nil
		},
	}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	svc := newDirectService(g, repo, newStubSysCredRepo(), &stubJwxtCache{})

	body, err := svc.GetJwxtClassScheduleQuery(context.Background(), "u1", JwxtClassScheduleQueryRequest{
		Semester:   "2024-2025-1",
		Department: "10",
		Grade:      "2024",
		Major:      "1004",
		ClassName:  "242",
	})
	require.NoError(t, err)
	require.Equal(t, "<table>class schedule</table>", string(body))
}

// TestGetJwxtClassScheduleQuery_UpstreamError 上游错误透传。
func TestGetJwxtClassScheduleQuery_UpstreamError(t *testing.T) {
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

	_, err := svc.GetJwxtClassScheduleQuery(context.Background(), "u1", JwxtClassScheduleQueryRequest{
		Semester:   "2024-2025-1",
		Department: "10",
		Grade:      "2024",
		Major:      "1004",
		ClassName:  "242",
	})
	require.Error(t, err)
}

// TestGetJwxtTeacherScheduleQuery 教师课表请求透传。
func TestGetJwxtTeacherScheduleQuery(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			require.Equal(t, "POST", method)
			require.Equal(t, "kbcx/kbxx_teacher_ifr", path)
			require.Equal(t, "2024-2025-1", params["xnxqh"])
			require.Equal(t, "9697EC28830EB8C8E0531583640A461C", params["kbjcmsid"])
			return []byte("<table>teacher</table>"), "", nil
		},
	}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	svc := newDirectService(g, repo, newStubSysCredRepo(), &stubJwxtCache{})

	body, err := svc.GetJwxtTeacherScheduleQuery(context.Background(), "u1", JwxtTeacherScheduleQueryRequest{
		JwxtScheduleFilter: JwxtScheduleFilter{Semester: "2024-2025-1", Department: "10"},
		TeacherName:        "张三",
	})
	require.NoError(t, err)
	require.Equal(t, "<table>teacher</table>", string(body))
}

// TestGetJwxtClassroomScheduleQuery 教室课表请求透传。
func TestGetJwxtClassroomScheduleQuery(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			require.Equal(t, "POST", method)
			require.Equal(t, "kbcx/kbxx_classroom_ifr", path)
			require.Equal(t, "2024-2025-1", params["xnxqh"])
			return []byte("<table>classroom</table>"), "", nil
		},
	}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	svc := newDirectService(g, repo, newStubSysCredRepo(), &stubJwxtCache{})

	body, err := svc.GetJwxtClassroomScheduleQuery(context.Background(), "u1", JwxtClassroomScheduleQueryRequest{
		JwxtScheduleFilter: JwxtScheduleFilter{Semester: "2024-2025-1"},
		CampusID:           "campus01",
	})
	require.NoError(t, err)
	require.Equal(t, "<table>classroom</table>", string(body))
}

// TestGetJwxtCourseScheduleQuery 课程课表请求透传。
func TestGetJwxtCourseScheduleQuery(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			require.Equal(t, "POST", method)
			require.Equal(t, "kbcx/kbxx_kc_ifr", path)
			require.Equal(t, "2024-2025-1", params["xnxqh"])
			require.Equal(t, "高等数学", params["kcmc"])
			return []byte("<table>course</table>"), "", nil
		},
	}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	svc := newDirectService(g, repo, newStubSysCredRepo(), &stubJwxtCache{})

	body, err := svc.GetJwxtCourseScheduleQuery(context.Background(), "u1", JwxtCourseScheduleQueryRequest{
		JwxtScheduleFilter: JwxtScheduleFilter{Semester: "2024-2025-1"},
		CourseName:         "高等数学",
	})
	require.NoError(t, err)
	require.Equal(t, "<table>course</table>", string(body))
}
