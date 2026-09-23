package application

import (
	"errors"
	"fmt"
	"testing"
	"time"

	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
	"github.com/stretchr/testify/require"
)

// examHTML 构造符合 ParseExamScheduleBytes 的考试安排 HTML（#dataList 下至少 10 列）。
func examHTML(rows ...string) string {
	h := `<table id="dataList"><tr><th>0</th><th>1</th><th>2</th><th>3</th><th>4</th><th>5</th><th>6</th><th>7</th><th>8</th><th>9</th><th>10</th></tr>`
	for _, r := range rows {
		h += r
	}
	return h + `</table>`
}

// TestGetJwxtExamSchedule_CacheHit 缓存命中直接返回。
func TestGetJwxtExamSchedule_CacheHit(t *testing.T) {
	g := &stubJwxtGateway{}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	svc := newDirectService(g, repo, newStubSysCredRepo(), &stubJwxtCache{getErr: nil, exams: []JwxtExamScheduleResponse{
		{CourseName: "高数", ExamTime: "2026-06-15 09:00"},
	}})

	exams, err := svc.GetJwxtExamSchedule(testCtx(jwxtCreds("20260001", "pass")), "u1", JwxtExamScheduleRequest{Semester: "2026-2027-1"})
	require.NoError(t, err)
	require.Len(t, exams, 1)
	require.Equal(t, "高数", exams[0].CourseName)
	require.Equal(t, int64(0), g.doCalls.Load(), "缓存命中不应请求教务")
}

// TestGetJwxtExamSchedule_FullChain 缓存 miss → 并发拉取正考/补考 → 排序过滤 → 回填缓存。
func TestGetJwxtExamSchedule_FullChain(t *testing.T) {
	// 考试时间取未来（相对当前），避免被 sortAndFilterExams 过滤
	futureC := time.Now().Add(30 * 24 * time.Hour).Format("2006-01-02 15:04")
	futureD := time.Now().Add(31 * 24 * time.Hour).Format("2006-01-02 15:04")
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			switch path {
			case "/xsks/xsksap_list": // 正考 C
				return []byte(examHTML(
					fmt.Sprintf(`<tr><td>1</td><td>a</td><td>b</td><td>c</td><td>d</td><td>高数C</td><td>张三</td><td>%s</td><td>A101</td><td>01</td><td></td></tr>`, futureC),
				)), "", nil
			case "/xsks/xsstk_list": // 补考 D
				return []byte(examHTML(
					fmt.Sprintf(`<tr><td>1</td><td>a</td><td>英语D</td><td>c</td><td>d</td><td>e</td><td>李四</td><td>B202</td><td>%s</td><td>02</td><td></td></tr>`, futureD),
				)), "", nil
			}
			return nil, "", nil
		},
	}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	cache := &stubJwxtCache{getErr: errors.New("miss")}
	svc := newDirectService(g, repo, newStubSysCredRepo(), cache)

	exams, err := svc.GetJwxtExamSchedule(testCtx(jwxtCreds("20260001", "pass")), "u1", JwxtExamScheduleRequest{Semester: "2026-2027-1"})
	require.NoError(t, err)
	require.Len(t, exams, 2)
	require.Equal(t, "高数C", exams[0].CourseName)
	require.Equal(t, "英语D", exams[1].CourseName)
	require.Equal(t, int64(1), cache.setCalls.Load(), "应回填缓存")
}

// TestGetJwxtExamSchedule_FetchError 并发拉取失败返回错误，不写缓存。
func TestGetJwxtExamSchedule_FetchError(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			if path == "/xsks/xsksap_list" {
				return nil, "", errors.New("c 正考拉取失败")
			}
			return []byte(examHTML()), "", nil
		},
	}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	cache := &stubJwxtCache{getErr: errors.New("miss")}
	svc := newDirectService(g, repo, newStubSysCredRepo(), cache)

	_, err := svc.GetJwxtExamSchedule(testCtx(jwxtCreds("20260001", "pass")), "u1", JwxtExamScheduleRequest{Semester: "2026-2027-1"})
	require.Error(t, err)
	require.Equal(t, int64(0), cache.setCalls.Load())
}

// TestSortAndFilterExams 过期考试被过滤，无效时间保留在末尾。
func TestSortAndFilterExams(t *testing.T) {
	past := time.Now().Add(-48 * time.Hour).Format("2006-01-02 15:04")
	future := time.Now().Add(48 * time.Hour).Format("2006-01-02 15:04")
	input := []JwxtExamScheduleResponse{
		{CourseName: "过期考试", ExamTime: past},
		{CourseName: "未来考试", ExamTime: future},
		{CourseName: "无时间", ExamTime: "bad"},
	}

	got := sortAndFilterExams(input)
	require.Len(t, got, 2)
	require.Equal(t, "未来考试", got[0].CourseName, "未来考试应保留且排前")
	require.Equal(t, "无时间", got[1].CourseName, "无效时间应保留在末尾")
}

// TestParseExamTime 合法与非法时间解析。
func TestParseExamTime(t *testing.T) {
	got, err := parseExamTime("2026-06-15 09:00:00")
	require.NoError(t, err)
	require.Equal(t, 2026, got.Year())

	_, err = parseExamTime("bad-time")
	require.Error(t, err)
}
