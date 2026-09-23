package application

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/shared/oplog"
	"github.com/domye/campus/pkg/apperror"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
	"github.com/stretchr/testify/require"
)

func TestBuildPlanScoreMapFromItems(t *testing.T) {
	items := []JwxtTrainingPlanItem{
		{CourseName: "高等数学", Completion: "已修(92)"},
		{CourseName: "大学英语", Completion: "已修(优秀)"},
		{CourseName: "体育", Completion: ""},
		{CourseName: "思想政治", Completion: "已修()"},
	}

	got := buildPlanScoreMapFromItems(items)
	if got["高等数学"] != "92" {
		t.Fatalf("高等数学成绩 = %q, want 92", got["高等数学"])
	}
	if got["大学英语"] != "优秀" {
		t.Fatalf("大学英语成绩 = %q, want 优秀", got["大学英语"])
	}
	if _, ok := got["体育"]; ok {
		t.Fatal("未完成课程不应写入培养方案成绩映射")
	}
	if _, ok := got["思想政治"]; ok {
		t.Fatal("空成绩不应写入培养方案成绩映射")
	}
}

// gradesHTML 构造符合 ParserJwxtGradesBytes 的成绩列表 HTML（#dataList 下 16 列）。
func gradesHTML(score string) string {
	return `<table id="dataList">
<tr><th>序号</th><th>学期</th><th>课程编号</th><th>课程名称</th><th>分组</th><th>成绩</th><th>标志</th><th>学分</th><th>总学时</th><th>绩点</th><th>补考学期</th><th>考试方式</th><th>考试类型</th><th>课程属性</th><th>课程性质</th><th>选课类型</th></tr>
<tr>
<td>1</td><td>2026-2027-1</td><td>C001</td><td>高等数学</td>
<td>主修</td><td><a href="cjcx?xs0101id=1&jx0404id=2&cj0708id=3">` + score + `</a></td>
<td>正常</td><td>4.0</td><td>64</td><td>4.0</td><td></td><td>闭卷</td><td>正常考试</td><td>必修</td><td>通识教育</td><td>普通</td>
</tr>
</table>`
}

// TestGetJwxtGrades 成绩查询透传教务请求（BuildJwxtURL 回归：/kscj/cjcx_list 带前缀）。
func TestGetJwxtGrades(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			require.Equal(t, "/kscj/cjcx_list", path)
			require.Equal(t, "2026-2027-1", params["kksj"])
			require.Equal(t, "必修", params["kcxz"])
			return []byte("<html>grades</html>"), "", nil
		},
	}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	svc := newDirectService(g, repo, newStubSysCredRepo(), &stubJwxtCache{})

	body, err := svc.GetJwxtGrades(testCtx(jwxtCreds("20260001", "pass")), "u1", JwxtGradeQueryRequest{Semester: "2026-2027-1", Type: "必修"})
	require.NoError(t, err)
	require.Equal(t, "<html>grades</html>", string(body))
}

// TestGetJwxtGradeDetail 成绩明细解析成功。
func TestGetJwxtGradeDetail(t *testing.T) {
	detailHTML := `<table id="dataList">
<tr><th>序号</th><th>期末成绩</th><th>期末比例</th><th>实验成绩</th><th>实验比例</th><th>平时成绩</th><th>平时比例</th><th>总成绩</th></tr>
<tr><td>1</td><td>90</td><td>0.6</td><td>95</td><td>0.1</td><td>88</td><td>0.3</td><td>91</td></tr>
</table>`
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			require.Equal(t, "/kscj/pscj_list.do", path)
			return []byte(detailHTML), "", nil
		},
	}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	svc := newDirectService(g, repo, newStubSysCredRepo(), &stubJwxtCache{})

	detail, err := svc.GetJwxtGradeDetail(testCtx(jwxtCreds("20260001", "pass")), "u1", JwxtGradeDetailRequest{Jx0404id: "2", Cj0708id: "3", Zcj: "91"})
	require.NoError(t, err)
	require.Equal(t, "90", detail.FinalExamScore)
	require.Equal(t, "91", detail.TotalScore)
}

// TestGetJwxtGradeDetail_UpstreamError 上游失败时包装为 UPSTREAM_ERROR。
func TestGetJwxtGradeDetail_UpstreamError(t *testing.T) {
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

	_, err := svc.GetJwxtGradeDetail(testCtx(jwxtCreds("20260001", "pass")), "u1", JwxtGradeDetailRequest{})
	var appErr *apperror.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
}

// TestGetJwxtGradeDetail_ParseError 明细解析失败包装为 INTERNAL_ERROR。
func TestGetJwxtGradeDetail_ParseError(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			return []byte(`<html>no dataList</html>`), "", nil
		},
	}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	svc := newDirectService(g, repo, newStubSysCredRepo(), &stubJwxtCache{})

	_, err := svc.GetJwxtGradeDetail(testCtx(jwxtCreds("20260001", "pass")), "u1", JwxtGradeDetailRequest{})
	var appErr *apperror.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, apperror.ErrCodeInternal, appErr.Code)
}

// ---------- 排名证明 PDF 固定样本 ----------

// rankingProofCMap 单字节 ToUnicode CMap：01-0B 映射中文，ASCII 走 bfrange。
const rankingProofCMap = `/CIDInit /ProcSet findresource begin
12 dict begin
begincmap
/CIDSystemInfo << /Registry (Adobe) /Ordering (UCS) /Supplement 0 >> def
/CMapName /Adobe-Identity-UCS def
/CMapType 2 def
1 begincodespacerange
<00> <FF>
endcodespacerange
12 beginbfchar
<01> <4E13>
<02> <4E1A>
<03> <6392>
<04> <540D>
<05> <FF1A>
<06> <5E73>
<07> <5747>
<08> <5B66>
<09> <5206>
<0A> <7EE9>
<0B> <70B9>
<20> <0020>
endbfchar
2 beginbfrange
<30> <39> <0030>
<2E> <2F> <002E>
endbfrange
endcmap
CMapName currentdict /CMap defineresource pop
end
end`

// rankingProofPDF 构造含"专业排名：56/95 平均学分绩：3.21"的最小合法 PDF。
// 文本按单字节编码：01=专 02=业 03=排 04=名 05=： 06=平 07=均 08=学 09=分 0A=绩。
func rankingProofPDF() []byte {
	textHex := "<0102030405 35 36 2F 39 35 20 060708090A05 33 2E 32 31>"
	objs := [][]byte{
		[]byte("<< /Type /Catalog /Pages 2 0 R >>"),
		[]byte("<< /Type /Pages /Kids [3 0 R] /Count 1 >>"),
		[]byte("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>"),
	}
	stream := []byte(fmt.Sprintf("BT /F1 12 Tf 50 700 Td %s Tj ET", textHex))
	objs = append(objs, []byte(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream)))
	// 无 /Encoding 键 → 文本提取走 ToUnicode CMap
	objs = append(objs, []byte("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /ToUnicode 6 0 R >>"))
	objs = append(objs, []byte(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(rankingProofCMap), rankingProofCMap)))

	var buf strings.Builder
	buf.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objs))
	for i, obj := range objs {
		offsets[i] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n", i+1)
		buf.Write(obj)
		buf.WriteString("\nendobj\n")
	}
	xrefPos := buf.Len()
	buf.WriteString("xref\n0 ")
	fmt.Fprintf(&buf, "%d\n", len(objs)+1)
	buf.WriteString("0000000000 65535 f \n")
	for _, off := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", off)
	}
	buf.WriteString("trailer\n<< /Size ")
	fmt.Fprintf(&buf, "%d /Root 1 0 R >>\n", len(objs)+1)
	fmt.Fprintf(&buf, "startxref\n%d\n%%%%EOF\n", xrefPos)
	return []byte(buf.String())
}

// TestGetJwxtRankingProof_FullChain 缓存 miss → 教务请求（dzqd/cjpmzmdy.do）→ PDF 解析 → 回填缓存。
func TestGetJwxtRankingProof_FullChain(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			// BuildJwxtURL 回归：无前导 / 的 dzqd/cjpmzmdy.do 必须拼出 /jsxsd/dzqd/cjpmzmdy.do
			require.Equal(t, "dzqd/cjpmzmdy.do", path)
			return rankingProofPDF(), "", nil
		},
	}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	cache := &stubJwxtCache{getErr: errors.New("miss")} // get 返回错误表示缓存未命中
	svc := newDirectService(g, repo, newStubSysCredRepo(), cache)

	result, err := svc.GetJwxtRankingProof(testCtx(jwxtCreds("20260001", "pass")), "u1", "0")
	require.NoError(t, err)
	require.Equal(t, "56", result.MajorRank)
	require.Equal(t, "95", result.MajorTotal)
	require.Equal(t, "3.21", result.AvgScore)
	require.Equal(t, int64(1), cache.setCalls.Load(), "解析成功应回填缓存")
}

// TestGetJwxtRankingProof_CacheHit 缓存命中直接返回，不发教务请求。
func TestGetJwxtRankingProof_CacheHit(t *testing.T) {
	g := &stubJwxtGateway{}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	// get 成功且写入了缓存值
	cache := &stubJwxtCache{getErr: nil, rankProof: &JwxtRankingProofResponse{MajorRank: "1", MajorTotal: "100", AvgScore: "4.2"}}
	svc := newDirectService(g, repo, newStubSysCredRepo(), cache)

	result, err := svc.GetJwxtRankingProof(testCtx(jwxtCreds("20260001", "pass")), "u1", "0")
	require.NoError(t, err)
	require.Equal(t, "1", result.MajorRank)
	require.Equal(t, int64(0), g.doCalls.Load(), "缓存命中不应发教务请求")
}

// TestGetJwxtRankingProof_NotPDF 教务返回非 PDF 时向上返回 INTERNAL_ERROR。
func TestGetJwxtRankingProof_NotPDF(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			return []byte("<html>login page</html>"), "", nil
		},
	}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	svc := newDirectService(g, repo, newStubSysCredRepo(), &stubJwxtCache{getErr: errors.New("miss")})

	_, err := svc.GetJwxtRankingProof(testCtx(jwxtCreds("20260001", "pass")), "u1", "0")
	var appErr *apperror.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, apperror.ErrCodeInternal, appErr.Code)
}

// TestGetJwxtRankingProof_UpstreamError 教务请求失败包装为 UPSTREAM_ERROR。
func TestGetJwxtRankingProof_UpstreamError(t *testing.T) {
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

	_, err := svc.GetJwxtRankingProof(testCtx(jwxtCreds("20260001", "pass")), "u1", "0")
	var appErr *apperror.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
}

// ---------- GetJwxtGradesWithPlan ----------

// TestGetJwxtGradesWithPlan_AppScoreFill 空分数用 jwxtapp 成绩补全。
func TestGetJwxtGradesWithPlan_AppScoreFill(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			// 成绩 HTML：高等数学成绩为空，等待补全
			return []byte(gradesHTML("")), "", nil
		},
	}
	// jwxtapp 返回成绩 JSON
	appJSON := `{"code":"1","Msg":"success","data":[{"studentID":"20260001","name":"张三","achievement":[{"courseName":"高等数学","fraction":"92","credit":4}]}]}`
	vpn := &stubVpnSessionManager{loginJwxtAppToken: "token-1", appRequestBody: []byte(appJSON)}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.VpnCasSysCode,
		Username: "vpn1", Password: encryptPwd(t, "vpnpass"),
	})
	appAdapter := &stubVpnAppAdapter{body: []byte(appJSON)}
	svc := NewService(g, vpn, nil, appAdapter, credential.NewResolver(repo), newStubSysCredRepo(), &stubJwxtCache{}, false, oplog.NewRecorder())

	grades, err := svc.GetJwxtGradesWithPlan(testCtx(appJwxtCreds()), "u1", JwxtGradeQueryRequest{Semester: "2026-2027-1"})
	require.NoError(t, err)
	require.Len(t, grades, 1)
	require.Equal(t, "高等数学", grades[0].CourseName)
	require.Equal(t, "92", grades[0].Score, "空分数应由 jwxtapp 补全")
}

// TestGetJwxtGradesWithPlan_PlanFallback jwxtapp 无数据时回退培养方案补全。
func TestGetJwxtGradesWithPlan_PlanFallback(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			return []byte(gradesHTML("")), "", nil
		},
	}
	// jwxtapp 返回空结果 → buildAppScoreMap 返回 nil
	appJSON := `{"code":"1","Msg":"success","data":[]}`
	vpn := &stubVpnSessionManager{loginJwxtAppToken: "token-1", appRequestBody: []byte(appJSON)}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.VpnCasSysCode,
		Username: "vpn1", Password: encryptPwd(t, "vpnpass"),
	})
	// 培养方案缓存命中：高等数学 已修(88)
	cache := &stubJwxtCache{getErr: nil, trainingPlan: []JwxtTrainingPlanItem{
		{CourseName: "高等数学", Completion: "已修(88)"},
	}}
	appAdapter := &stubVpnAppAdapter{body: []byte(appJSON)}
	svc := NewService(g, vpn, nil, appAdapter, credential.NewResolver(repo), newStubSysCredRepo(), cache, false, oplog.NewRecorder())

	grades, err := svc.GetJwxtGradesWithPlan(testCtx(jwxtCreds("20260001", "pass")), "u1", JwxtGradeQueryRequest{Semester: "2026-2027-1"})
	require.NoError(t, err)
	require.Len(t, grades, 1)
	require.Equal(t, "88", grades[0].Score, "jwxtapp 为空时由培养方案补全")
}

// TestGetJwxtGradesWithPlan_NoScoreSource 两个补全源都不可用时仍返回成绩，但标记结果可能不完整。
func TestGetJwxtGradesWithPlan_NoScoreSource(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			// 已有成绩 85，不应被覆盖
			return []byte(gradesHTML("85")), "", nil
		},
	}
	// jwxtapp 返回错误 → buildAppScoreMap 返回 nil
	vpn := &stubVpnSessionManager{appRequestErr: errors.New("app down")}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.VpnCasSysCode,
		Username: "vpn1", Password: encryptPwd(t, "vpnpass"),
	})
	// 培养方案缓存 miss
	cache := &stubJwxtCache{getErr: errors.New("miss")}
	appAdapter := &stubVpnAppAdapter{bodyErr: errors.New("app down")}
	svc := NewService(g, vpn, nil, appAdapter, credential.NewResolver(repo), newStubSysCredRepo(), cache, false, oplog.NewRecorder())

	grades, err := svc.GetJwxtGradesWithPlan(testCtx(jwxtCreds("20260001", "pass")), "u1", JwxtGradeQueryRequest{Semester: "2026-2027-1"})
	// 主数据源成功：成绩必须带回，同时用 partial 标记声明补全失败。
	require.Len(t, grades, 1)
	require.Equal(t, "85", grades[0].Score, "已有成绩不应被覆盖")
	var appErr *apperror.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, apperror.ErrCodeUpstreamPartialResult, appErr.Code)
}
