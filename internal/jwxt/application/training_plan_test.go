package application

import (
	"errors"
	"testing"

	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
	"github.com/stretchr/testify/require"
)

// trainingPlanHTML 构造符合 ParserTrainingPlanBytes 的培养方案 HTML（#mxh 下 16 列完整行）。
func trainingPlanHTML(rows ...string) string {
	h := `<table id="mxh"><tr><th>课程体系</th><th>选课组</th><th>课程编号</th><th>课程名称</th><th>完成情况</th><th>课程性质</th><th>课程属性</th><th>学分</th><th>8</th><th>9</th><th>10</th><th>11</th><th>12</th><th>13</th><th>总学时</th><th>开设学期</th></tr>
<tr><th>2</th><th>3</th><th>4</th><th>5</th><th>6</th><th>7</th><th>8</th><th>9</th><th>10</th><th>11</th><th>12</th><th>13</th><th>14</th><th>15</th><th>16</th><th>17</th></tr>`
	for _, r := range rows {
		h += r
	}
	return h + `</table>`
}

// TestGetJwxtTrainingPlan_CacheHit 缓存命中直接筛选。
func TestGetJwxtTrainingPlan_CacheHit(t *testing.T) {
	g := &stubJwxtGateway{}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	cache := &stubJwxtCache{getErr: nil, trainingPlan: []JwxtTrainingPlanItem{
		{CourseName: "高等数学", CourseAttr: "必修", Semester: "1"},
		{CourseName: "大学英语", CourseAttr: "必修", Semester: "2"},
	}}
	svc := newDirectService(g, repo, newStubSysCredRepo(), cache)

	// 无筛选条件返回全量
	all, err := svc.GetJwxtTrainingPlan(testCtx(jwxtCreds("20260001", "pass")), "u1", JwxtTrainingPlanFilter{})
	require.NoError(t, err)
	require.Len(t, all, 2)
	require.Equal(t, int64(0), g.doCalls.Load(), "缓存命中不应请求教务")

	// 按学期筛选
	filtered, err := svc.GetJwxtTrainingPlan(testCtx(jwxtCreds("20260001", "pass")), "u1", JwxtTrainingPlanFilter{Semester: "2"})
	require.NoError(t, err)
	require.Len(t, filtered, 1)
	require.Equal(t, "大学英语", filtered[0].CourseName)
}

// TestGetJwxtTrainingPlan_FullChain 缓存 miss → 教务拉取 → 解析 → 回填缓存。
func TestGetJwxtTrainingPlan_FullChain(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			require.Equal(t, "/pyfa/topyfamx", path)
			return []byte(trainingPlanHTML(
				`<tr><td>专业教育</td><td>组1</td><td>P001</td><td>数据结构</td><td>已修(91)</td><td>专业核心</td><td>必修</td><td>3</td><td>1</td><td>2</td><td>3</td><td>4</td><td>5</td><td>6</td><td>48</td><td>2026-2027-1</td></tr>`,
			)), "", nil
		},
	}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	cache := &stubJwxtCache{getErr: errors.New("miss")}
	svc := newDirectService(g, repo, newStubSysCredRepo(), cache)

	items, err := svc.GetJwxtTrainingPlan(testCtx(jwxtCreds("20260001", "pass")), "u1", JwxtTrainingPlanFilter{})
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, "数据结构", items[0].CourseName)
	require.Equal(t, "专业教育", items[0].CourseSystem)
	require.Equal(t, "已修(91)", items[0].Completion)
	require.Equal(t, int64(1), cache.setCalls.Load(), "应回填缓存")
}

// TestGetJwxtTrainingPlan_UpstreamError 上游失败透传。
func TestGetJwxtTrainingPlan_UpstreamError(t *testing.T) {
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
	svc := newDirectService(g, repo, newStubSysCredRepo(), &stubJwxtCache{getErr: errors.New("miss")})

	_, err := svc.GetJwxtTrainingPlan(testCtx(jwxtCreds("20260001", "pass")), "u1", JwxtTrainingPlanFilter{})
	require.Error(t, err)
}

// TestGetJwxtTrainingPlan_EmptyHtml 教务返回无表格 HTML 时返回空列表（解析不报错）。
func TestGetJwxtTrainingPlan_EmptyHtml(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			return []byte(`<html>no table</html>`), "", nil
		},
	}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	svc := newDirectService(g, repo, newStubSysCredRepo(), &stubJwxtCache{getErr: errors.New("miss")})

	items, err := svc.GetJwxtTrainingPlan(testCtx(jwxtCreds("20260001", "pass")), "u1", JwxtTrainingPlanFilter{})
	require.NoError(t, err)
	require.Empty(t, items)
}

// TestFilterItems 培养方案筛选：课程体系/属性/名称（大小写不敏感）/学期。
func TestFilterItems(t *testing.T) {
	items := []JwxtTrainingPlanItem{
		{CourseName: "高等数学", CourseSystem: "通识教育", CourseAttr: "必修", Semester: "1"},
		{CourseName: "大学英语", CourseSystem: "通识教育", CourseAttr: "必修", Semester: "2"},
		{CourseName: "数据结构", CourseSystem: "专业教育", CourseAttr: "选修", Semester: "2"},
	}

	require.Len(t, filterItems(items, JwxtTrainingPlanFilter{}), 3, "空筛选返回全量")

	got := filterItems(items, JwxtTrainingPlanFilter{CourseSystem: "专业教育"})
	require.Len(t, got, 1)
	require.Equal(t, "数据结构", got[0].CourseName)

	got = filterItems(items, JwxtTrainingPlanFilter{CourseName: "大学"})
	require.Len(t, got, 1)
	require.Equal(t, "大学英语", got[0].CourseName)

	got = filterItems(items, JwxtTrainingPlanFilter{CourseAttr: "选修", Semester: "2"})
	require.Len(t, got, 1)
	require.Equal(t, "数据结构", got[0].CourseName)

	got = filterItems(items, JwxtTrainingPlanFilter{Semester: "不存在"})
	require.Len(t, got, 0)
}
