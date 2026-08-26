package parser

import (
	"testing"

	"github.com/domye/campus/internal/jwxt/domain"
	"github.com/stretchr/testify/require"
)

// TestParseClassSchedule 解析课程表：教师/课程名/周次/教室从课程块提取。
func TestParseClassSchedule(t *testing.T) {
	// #kbtable 首行为表头；课程行 th 为节次，td 为各天课程块（.kbcontent）。
	body := []byte(`<table id="kbtable">
<tr><th></th><th>星期一</th><th>星期二</th></tr>
<tr><th>第1,2节</th>
<td><div class="kbcontent"><font title="老师">李四</font><br/>高等数学<br/><font title="周次(节次)">1-16周(周)[01-02节]</font><br/><font title="教室">教1-101</font></div></td>
<td><div class="kbcontent"><font title="老师">王五</font><br/>大学英语<br/><font title="周次(节次)">1-8周(周)[01-02节]</font><br/><font title="教室">教2-205</font></div></td>
</tr>
</table>`)

	got, err := ParseClassSchedule(body)
	require.NoError(t, err)
	require.Len(t, got, 2)

	require.Equal(t, "高等数学", got[0].CourseName)
	require.Equal(t, "李四", got[0].Teacher)
	require.Equal(t, "星期一", got[0].Weekday)
	require.Equal(t, "第1,2节", got[0].Section)
	require.Equal(t, "1-16周", got[0].WeekRange)
	require.Equal(t, "教1-101", got[0].ClassRoom)

	require.Equal(t, "大学英语", got[1].CourseName)
	require.Equal(t, "王五", got[1].Teacher)
	require.Equal(t, "星期二", got[1].Weekday)
	require.Equal(t, "1-8周", got[1].WeekRange)
}

// TestParseClassSchedule_SkipInvalidRow 跳过备注行与节次缺失行。
func TestParseClassSchedule_SkipInvalidRow(t *testing.T) {
	body := []byte(`<table id="kbtable">
<tr><th></th><th>星期一</th></tr>
<tr><th>备注</th><td></td></tr>
<tr><th>上午</th><td><div class="kbcontent">无节次信息</div></td></tr>
</table>`)

	got, err := ParseClassSchedule(body)
	require.NoError(t, err)
	require.Empty(t, got)
}

// TestParseClassSchedule_Kbcontent1 解析班级/教师/教室/课程课表格式（kbcontent1 纯文本换行）。
// 真实响应：课程名\n班级名<br>教师\n(周次)<br>教室，无 <font> 标签。
func TestParseClassSchedule_Kbcontent1(t *testing.T) {
	body := []byte(`<table id="kbtable">
<tr><th></th><th>星期一</th><th>星期二</th></tr>
<tr><th>第1,2节</th>
<td><div id='' class="kbcontent1">人格心理学
临班1328<br>俞超
(7-11周)<br>
教三南405
</div></td>
<td><div id='' class="kbcontent1">社会心理学
临班1329<br>李四
(1-8周)<br>
教二北208
</div></td>
</tr>
</table>`)

	got, err := ParseClassSchedule(body)
	require.NoError(t, err)
	require.Len(t, got, 2)

	require.Equal(t, "人格心理学", got[0].CourseName)
	require.Equal(t, "俞超", got[0].Teacher)
	require.Equal(t, "星期一", got[0].Weekday)
	require.Equal(t, "第1,2节", got[0].Section)
	require.Equal(t, "7-11周", got[0].WeekRange)
	require.Equal(t, "教三南405", got[0].ClassRoom)

	require.Equal(t, "社会心理学", got[1].CourseName)
	require.Equal(t, "李四", got[1].Teacher)
	require.Equal(t, "星期二", got[1].Weekday)
	require.Equal(t, "1-8周", got[1].WeekRange)
}

// TestParserJwxtGradesBytes 解析成绩列表，含明细链接查询参数提取。
func TestParserJwxtGradesBytes(t *testing.T) {
	body := []byte(`<table id="dataList">
<tr><th>序号</th><th>学期</th><th>课程号</th><th>课程名</th><th>组</th><th>成绩</th><th>标识</th><th>学分</th><th>学时</th><th>绩点</th><th>补考学期</th><th>考试方式</th><th>考试类型</th><th>属性</th><th>性质</th><th>选修</th></tr>
<tr>
<td>1</td><td>2025-2026-1</td><td>CS101</td><td>数据结构</td><td></td>
<td><a href="/xspj/xsxj/xxx.do?xs0101id=101&jx0404id=202&cj0708id=303">95</a></td>
<td></td><td>4.0</td><td>64</td><td>4.5</td><td></td><td>考试</td><td>正考</td><td>必修</td><td>专业基础课</td><td>限选</td>
</tr>
</table>`)

	got, err := ParserJwxtGradesBytes(body)
	require.NoError(t, err)
	require.Len(t, got, 1)

	g := got[0]
	require.Equal(t, "1", g.SerialNumber)
	require.Equal(t, "数据结构", g.CourseName)
	require.Equal(t, "95", g.Score)
	require.Equal(t, "95", g.Zcj) // Zcj 与 Score 一致
	require.Equal(t, "4.0", g.Credit)
	require.Equal(t, "4.5", g.GPA)
	require.Equal(t, "101", g.Xs0101id)
	require.Equal(t, "202", g.Jx0404id)
	require.Equal(t, "303", g.Cj0708id)
	require.Equal(t, "考试", g.ExamMethod)
}

// TestParserJwxtGradeDetailBytes 解析成绩明细。
func TestParserJwxtGradeDetailBytes(t *testing.T) {
	body := []byte(`<table id="dataList">
<tr><th>序号</th><th>期末</th><th>期末比例</th><th>实验</th><th>实验比例</th><th>平时</th><th>平时比例</th><th>总成绩</th></tr>
<tr><td>1</td><td>90</td><td>60%</td><td>85</td><td>10%</td><td>88</td><td>30%</td><td>89</td></tr>
</table>`)

	got, err := ParserJwxtGradeDetailBytes(body)
	require.NoError(t, err)
	require.Equal(t, "90", got.FinalExamScore)
	require.Equal(t, "60%", got.FinalExamRatio)
	require.Equal(t, "85", got.LabScore)
	require.Equal(t, "10%", got.LabRatio)
	require.Equal(t, "88", got.RegularScore)
	require.Equal(t, "30%", got.RegularRatio)
	require.Equal(t, "89", got.TotalScore)
}

// TestParserJwxtGradeDetailBytes_NoRow 无明细行时返回错误，不返回空结果。
func TestParserJwxtGradeDetailBytes_NoRow(t *testing.T) {
	body := []byte(`<table id="dataList"><tr><th>序号</th><th>期末</th></tr></table>`)

	_, err := ParserJwxtGradeDetailBytes(body)
	require.Error(t, err)
	require.Contains(t, err.Error(), "未找到成绩明细数据")
}

// TestParseExamScheduleBytes_C 解析正考安排列映射（课程/教师/时间/考场/座位）。
func TestParseExamScheduleBytes_C(t *testing.T) {
	body := []byte(`<table id="dataList">
<tr><th>序号</th><th>a</th><th>b</th><th>c</th><th>d</th><th>课程</th><th>教师</th><th>时间</th><th>考场</th><th>座位</th></tr>
<tr><td>1</td><td>a</td><td>b</td><td>c</td><td>d</td><td>高等数学</td><td>王老师</td><td>2026-06-20 08:00</td><td>A101</td><td>25</td></tr>
</table>`)

	got, err := ParseExamScheduleBytes(body, domain.CExamSchedule)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, "高等数学", got[0].CourseName)
	require.Equal(t, "王老师", got[0].Teacher)
	require.Equal(t, "2026-06-20 08:00", got[0].ExamTime)
	require.Equal(t, "A101", got[0].ExamRoom)
	require.Equal(t, "25", got[0].SeatNum)
}

// TestParseExamScheduleBytes_D 解析补考安排列映射（课程列不同）。
func TestParseExamScheduleBytes_D(t *testing.T) {
	body := []byte(`<table id="dataList">
<tr><th>序号</th><th>a</th><th>课程</th><th>c</th><th>d</th><th>e</th><th>教师</th><th>考场</th><th>时间</th><th>座位</th></tr>
<tr><td>1</td><td>a</td><td>补考数学</td><td>c</td><td>d</td><td>e</td><td>李老师</td><td>B202</td><td>2026-07-01 10:00</td><td>30</td></tr>
</table>`)

	got, err := ParseExamScheduleBytes(body, domain.DExamSchedule)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, "补考数学", got[0].CourseName)
	require.Equal(t, "李老师", got[0].Teacher)
	require.Equal(t, "2026-07-01 10:00", got[0].ExamTime)
	require.Equal(t, "B202", got[0].ExamRoom)
	require.Equal(t, "30", got[0].SeatNum)
}

// TestParseExamScheduleBytes_Empty 空输入返回空结果而非错误。
func TestParseExamScheduleBytes_Empty(t *testing.T) {
	got, err := ParseExamScheduleBytes(nil, domain.CExamSchedule)
	require.NoError(t, err)
	require.Empty(t, got)
}

// TestParseJwxtTextbooksBytes 解析教材确认表（列偏移 1..9）。
func TestParseJwxtTextbooksBytes(t *testing.T) {
	body := []byte(`<table class="Nsb_table">
<tr><th>序号</th><th>课程</th><th>ISBN</th><th>教材</th><th>版次</th><th>出版社</th><th>备注</th><th>教师</th><th>院系</th><th>征订状态</th><th>x</th></tr>
<tr><td>1</td><td>高等数学</td><td>978-7-111-12345</td><td>高等数学（第七版）</td><td>第七版</td><td>高教社</td><td>自备</td><td>王老师</td><td>理学院</td><td>已征订</td><td></td></tr>
</table>`)

	got, err := ParseJwxtTextbooksBytes(body)
	require.NoError(t, err)
	require.Len(t, got, 1)

	it := got[0]
	require.Equal(t, "高等数学", it.CourseName)
	require.Equal(t, "978-7-111-12345", it.ISBN)
	require.Equal(t, "高等数学（第七版）", it.TextbookName)
	require.Equal(t, "第七版", it.Edition)
	require.Equal(t, "高教社", it.Publisher)
	require.Equal(t, "自备", it.Remark)
	require.Equal(t, "王老师", it.Teacher)
	require.Equal(t, "已征订", it.OrderStatus)
}

// TestParserTrainingPlanBytes 解析培养方案：16TD 行带课程体系列（含应修后缀截断），
// 15TD 行继承课程体系。
func TestParserTrainingPlanBytes(t *testing.T) {
	body := []byte(`<table id="mxh">
<tr><th>课程体系</th><th>选课组</th><th>编号</th><th>课程</th><th>完成</th><th>性质</th><th>属性</th><th>学分</th><th>a</th><th>b</th><th>c</th><th>d</th><th>e</th><th>f</th><th>学时</th><th>学期</th></tr>
<tr><th>h2</th></tr>
<tr>
<td>专业教育(应修 45.0 / 已修 30.0)</td>
<td>组1</td><td>C001</td><td>数据结构</td><td>已修</td><td>必修</td><td>专业核心课</td><td>4.0</td><td>a</td><td>b</td><td>c</td><td>d</td><td>e</td><td>f</td><td>64</td><td>第2学期</td>
</tr>
<tr>
<td>组2</td><td>C002</td><td>操作系统</td><td></td><td>选修</td><td>专业选修课</td><td>3.0</td><td>a</td><td>b</td><td>c</td><td>d</td><td>e</td><td>f</td><td>48</td><td>第3学期</td>
</tr>
<tr><td>小计</td><td>...</td></tr>
</table>`)

	got, err := ParserTrainingPlanBytes(body)
	require.NoError(t, err)
	require.Len(t, got, 2)

	// 16TD 完整行：课程体系列存在且去掉 (应修...) 后缀
	require.Equal(t, "专业教育", got[0].CourseSystem)
	require.Equal(t, "C001", got[0].CourseID)
	require.Equal(t, "数据结构", got[0].CourseName)
	require.Equal(t, "已修", got[0].Completion)
	require.Equal(t, "4.0", got[0].Credit)
	require.Equal(t, "64", got[0].TotalHours)
	require.Equal(t, "第2学期", got[0].Semester)

	// 15TD 行：无课程体系列，偏移 -1，继承上一行课程体系
	require.Equal(t, "专业教育", got[1].CourseSystem)
	require.Equal(t, "C002", got[1].CourseID)
	require.Equal(t, "操作系统", got[1].CourseName)
	require.Equal(t, "3.0", got[1].Credit)
	require.Equal(t, "48", got[1].TotalHours)
	require.Equal(t, "第3学期", got[1].Semester)
}

// TestParseRankingProof 从 PDF 纯文本提取专业排名与平均学分绩。
func TestParseRankingProof(t *testing.T) {
	text := "某某大学成绩排名证明\n专业排名：12/95\n平均学分绩：3.42"

	got, err := ParseRankingProof(text)
	require.NoError(t, err)
	require.Equal(t, "12", got.MajorRank)
	require.Equal(t, "95", got.MajorTotal)
	require.Equal(t, "3.42", got.AvgScore)
}

// TestParseRankingProof_Fallback 正则未命中（非"专业/年级排名"前缀）时兜底解析键值对。
// 注意：fallback 路径只做 key-value 直取，不拆分 "8/60" 排名格式，MajorRank 保持原样。
func TestParseRankingProof_Fallback(t *testing.T) {
	text := "综合排名：8/60\n专业总人数：60\n平均学分绩点：3.85"

	got, err := ParseRankingProof(text)
	require.NoError(t, err)
	require.Equal(t, "8/60", got.MajorRank)
	require.Equal(t, "60", got.MajorTotal)
	require.Equal(t, "3.85", got.AvgScore)
}

// TestParseRankingProof_Unrecognized 无法识别的文本返回错误。
func TestParseRankingProof_Unrecognized(t *testing.T) {
	_, err := ParseRankingProof("这是一份没有排名字段的文本")
	require.Error(t, err)
}
