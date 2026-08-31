package application

import (
	"context"
	"errors"
	"testing"

	extSysUserDB "github.com/domye/campus/storage/database/ext_sys_user"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
	"github.com/stretchr/testify/require"
)

// tableHTML 最小有效实体课表 HTML（表头2行 + 1数据行 + 1课程单元格）。
const tableHTML = `<table id="kbtable">
<tr><th></th><th colspan="6">星期一</th></tr>
<tr><td>实体\节次</td><td>0102</td><td>0304</td></tr>
<tr><td>实体A</td><td><div class="kbcontent1">课程甲实体A<br>李四<br>(1-16周)<br>教1-101</div></td><td></td></tr>
</table>`

func newTestService(t *testing.T, g *stubJwxtGateway) *Service {
	t.Helper()
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	return newDirectService(g, repo, newStubSysCredRepo(), &stubJwxtCache{})
}

// TestGetJwxtMySchedule 课表请求透传（BuildJwxtURL 回归：xskb/xskb_list.do 无前导 / 拼出 /jsxsd/xskb/xskb_list.do）。
// classScheduleHTML 最小有效个人课表 HTML（ParseClassSchedule 专用）。
const classScheduleHTML = `<table id="kbtable">
<tr><th></th><th>星期一</th><th>星期二</th></tr>
<tr><th>第1-2节</th>
<td><div class="kbcontent">高等数学<br/><font title='老师'>张三</font><font title='周次(节次)'>1-16(周)</font><font title='教室'>教1-101</font></div></td>
<td></td>
</tr>
</table>`

func TestGetJwxtMySchedule(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			require.Equal(t, "xskb/xskb_list.do", path)
			require.Equal(t, "2026-2027-1", params["xnxq01id"])
			require.Equal(t, 1, len(params))
			return []byte(classScheduleHTML), "", nil
		},
	}
	svc := newTestService(t, g)

	items, err := svc.GetJwxtMySchedule(context.Background(), "u1", JwxtClassScheduleRequest{Semester: "2026-2027-1"})
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, "高等数学", items[0].CourseName)
	require.Equal(t, "张三", items[0].Teacher)
}

// TestGetJwxtClassSchedule_UpstreamError 上游错误透传。
func TestGetJwxtClassSchedule_UpstreamError(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			return nil, "", errors.New("upstream down")
		},
	}
	svc := newTestService(t, g)

	_, err := svc.GetJwxtMySchedule(context.Background(), "u1", JwxtClassScheduleRequest{})
	require.Error(t, err)
}

// TestGetJwxtClassScheduleQuery 班级课表：参数透传 + 解析结果。
func TestGetJwxtClassScheduleQuery(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			require.Equal(t, "POST", method)
			require.Equal(t, "kbcx/kbxx_xzb_ifr", path)
			require.Equal(t, "2024-2025-1", params["xnxqh"])
			require.Equal(t, "10", params["skyx"])
			require.Equal(t, "2024", params["sknj"])
			require.Equal(t, "1004", params["skzy"])
			require.Equal(t, "242", params["skbj"])
			return []byte(tableHTML), "", nil
		},
	}
	svc := newTestService(t, g)

	items, err := svc.GetJwxtClassScheduleQuery(context.Background(), "u1", JwxtClassScheduleQueryRequest{
		JwxtScheduleFilter: JwxtScheduleFilter{Semester: "2024-2025-1", Department: "10"},
		Grade:              "2024",
		Major:              "1004",
		ClassName:          "242",
	})
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, "实体A", items[0].EntityName)
	require.Equal(t, "课程甲实体A", items[0].CourseName)
	require.Equal(t, "李四", items[0].Teacher)
}

// TestGetJwxtClassScheduleQuery_UpstreamError 上游错误透传。
func TestGetJwxtClassScheduleQuery_UpstreamError(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			return nil, "", errors.New("upstream down")
		},
	}
	svc := newTestService(t, g)

	_, err := svc.GetJwxtClassScheduleQuery(context.Background(), "u1", JwxtClassScheduleQueryRequest{
		JwxtScheduleFilter: JwxtScheduleFilter{Semester: "2024-2025-1", Department: "10"},
		Grade:              "2024",
		Major:              "1004",
		ClassName:          "242",
	})
	require.Error(t, err)
}

// TestGetJwxtTeacherScheduleQuery 教师课表：参数透传 + 解析结果。
func TestGetJwxtTeacherScheduleQuery(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			require.Equal(t, "POST", method)
			require.Equal(t, "kbcx/kbxx_teacher_ifr", path)
			require.Equal(t, "2024-2025-1", params["xnxqh"])
			require.Equal(t, "张三", params["skjs"])
			return []byte(tableHTML), "", nil
		},
	}
	svc := newTestService(t, g)

	items, err := svc.GetJwxtTeacherScheduleQuery(context.Background(), "u1", JwxtTeacherScheduleQueryRequest{
		JwxtScheduleFilter: JwxtScheduleFilter{Semester: "2024-2025-1", Department: "10"},
		TeacherName:        "张三",
	})
	require.NoError(t, err)
	require.Len(t, items, 1)
}

// TestGetJwxtClassroomScheduleQuery 教室课表：参数透传 + 解析结果。
func TestGetJwxtClassroomScheduleQuery(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			require.Equal(t, "POST", method)
			require.Equal(t, "kbcx/kbxx_classroom_ifr", path)
			require.Equal(t, "2024-2025-1", params["xnxqh"])
			require.Equal(t, "campus01", params["xqid"])
			return []byte(tableHTML), "", nil
		},
	}
	svc := newTestService(t, g)

	items, err := svc.GetJwxtClassroomScheduleQuery(context.Background(), "u1", JwxtClassroomScheduleQueryRequest{
		JwxtScheduleFilter: JwxtScheduleFilter{Semester: "2024-2025-1"},
		CampusID:           "campus01",
	})
	require.NoError(t, err)
	require.Len(t, items, 1)
}

// TestGetJwxtCourseScheduleQuery 课程课表：参数透传 + 解析结果。
func TestGetJwxtCourseScheduleQuery(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			require.Equal(t, "POST", method)
			require.Equal(t, "kbcx/kbxx_kc_ifr", path)
			require.Equal(t, "2024-2025-1", params["xnxqh"])
			require.Equal(t, "高等数学", params["kcmc"])
			return []byte(tableHTML), "", nil
		},
	}
	svc := newTestService(t, g)

	items, err := svc.GetJwxtCourseScheduleQuery(context.Background(), "u1", JwxtCourseScheduleQueryRequest{
		JwxtScheduleFilter: JwxtScheduleFilter{Semester: "2024-2025-1"},
		CourseName:         "高等数学",
	})
	require.NoError(t, err)
	require.Len(t, items, 1)
}
