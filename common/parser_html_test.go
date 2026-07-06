package common

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParserJwxtGradesParsesRowsAndDetailParams(t *testing.T) {
	html := `
<table id="dataList">
	<tr><th>header</th></tr>
	<tr>
		<td>1</td><td>2025-2026-1</td><td>MATH001</td><td>高等数学</td>
		<td>01</td><td><a href="detail?xs0101id=stu1&jx0404id=task1&cj0708id=score1">96</a></td>
		<td>正常</td><td>4.0</td><td>64</td><td>4.0</td><td></td>
		<td>考试</td><td>正考</td><td>必修</td><td>公共基础课</td><td>非任选</td>
	</tr>
</table>`

	grades, err := ParserJwxtGrades(html)

	require.NoError(t, err)
	require.Len(t, grades, 1)
	require.Equal(t, "1", grades[0].SerialNumber)
	require.Equal(t, "2025-2026-1", grades[0].Term)
	require.Equal(t, "MATH001", grades[0].CourseCode)
	require.Equal(t, "高等数学", grades[0].CourseName)
	require.Equal(t, "96", grades[0].Score)
	require.Equal(t, "96", grades[0].Zcj)
	require.Equal(t, "stu1", grades[0].Xs0101id)
	require.Equal(t, "task1", grades[0].Jx0404id)
	require.Equal(t, "score1", grades[0].Cj0708id)
}

func TestParserJwxtGradeDetailParsesScoreColumns(t *testing.T) {
	html := `
<table id="dataList">
	<tr><th>header</th></tr>
	<tr>
		<td>1</td><td>90</td><td>60%</td><td>88</td><td>10%</td>
		<td>95</td><td>30%</td><td>92</td>
	</tr>
</table>`

	detail, err := ParserJwxtGradeDetail(html)

	require.NoError(t, err)
	require.Equal(t, "90", detail.FinalExamScore)
	require.Equal(t, "60%", detail.FinalExamRatio)
	require.Equal(t, "88", detail.LabScore)
	require.Equal(t, "10%", detail.LabRatio)
	require.Equal(t, "95", detail.RegularScore)
	require.Equal(t, "30%", detail.RegularRatio)
	require.Equal(t, "92", detail.TotalScore)
}

func TestParserJwxtGradeDetailReturnsErrorWhenDataMissing(t *testing.T) {
	detail, err := ParserJwxtGradeDetail(`<table id="dataList"><tr><th>header</th></tr></table>`)

	require.Nil(t, detail)
	require.ErrorContains(t, err, "未找到成绩明细数据")
}

func TestParseExamScheduleParsesNormalAndMakeupLayouts(t *testing.T) {
	normalHTML := `
<table id="dataList">
	<tr><th>header</th></tr>
	<tr>
		<td>0</td><td>1</td><td>2</td><td>3</td><td>4</td>
		<td>正考课程</td><td>张老师</td><td>2026-01-05 09:00</td><td>教一101</td><td>12</td>
	</tr>
</table>`
	makeupHTML := `
<table id="dataList">
	<tr><th>header</th></tr>
	<tr>
		<td>0</td><td>1</td><td>补考课程</td><td>3</td><td>4</td>
		<td>5</td><td>李老师</td><td>教二202</td><td>2026-02-05 14:00</td><td>8</td>
	</tr>
</table>`

	normal := ParseExamSchedule(normalHTML, CExamSchedule)
	makeup := ParseExamSchedule(makeupHTML, DExamSchedule)

	require.Equal(t, []string{"正考课程", "张老师", "2026-01-05 09:00", "教一101", "12"}, []string{
		normal[0].CourseName,
		normal[0].Teacher,
		normal[0].ExamTime,
		normal[0].ExamRoom,
		normal[0].SeatNum,
	})
	require.Equal(t, []string{"补考课程", "李老师", "2026-02-05 14:00", "教二202", "8"}, []string{
		makeup[0].CourseName,
		makeup[0].Teacher,
		makeup[0].ExamTime,
		makeup[0].ExamRoom,
		makeup[0].SeatNum,
	})
	require.Nil(t, ParseExamSchedule("   ", CExamSchedule))
}

func TestParseClassScheduleParsesCourseBlockAndIgnoresHiddenBlocks(t *testing.T) {
	html := `
<table id="kbtable">
	<tr><th></th><th>一</th><th>二</th></tr>
	<tr>
		<th>第1,2节</th>
		<td>
			<div class="kbcontent">
				高等数学<br>
				<font title="老师">张三</font><br>
				<font title="周次(节次)">1-9,11(周)[01-02节]</font><br>
				<font title="教室">教一101</font>
			</div>
		</td>
		<td><div class="kbcontent sykb1">应忽略</div></td>
	</tr>
</table>`

	courses, err := ParseClassSchedule(html)

	require.NoError(t, err)
	require.Len(t, courses, 1)
	require.Equal(t, "高等数学", courses[0].CourseName)
	require.Equal(t, "张三", courses[0].Teacher)
	require.Equal(t, "星期一", courses[0].Weekday)
	require.Equal(t, "第1,2节", courses[0].Section)
	require.Equal(t, "1-9,11", courses[0].WeekRange)
	require.Equal(t, "教一101", courses[0].ClassRoom)
}

func TestParseJwxtWeeklyScheduleParsesTitleAttributes(t *testing.T) {
	html := `
<table id="tab1">
	<tbody>
		<tr>
			<td>第1,2节
08:00</td>
			<td><p title="课程名称：大学英语<br/>上课地点：教二202"></p></td>
			<td></td><td></td><td></td><td></td><td></td><td></td>
		</tr>
	</tbody>
</table>`

	courses := ParseJwxtWeeklySchedule(html)

	require.Len(t, courses, 1)
	require.Equal(t, 1, courses[0].DayOfWeek)
	require.Equal(t, "第1,2节", courses[0].Section)
	require.Equal(t, "大学英语", courses[0].CourseName)
	require.Equal(t, "教二202", courses[0].ClassRoom)
}

func TestParseAcademicNotificationsNormalizesAndResolvesItems(t *testing.T) {
	html := `
<div class="scienceYield">
	<ul>
		<li>
			<a href="../info/123.htm">
				<h3>  学业   通知  </h3>
				<p class="time">图片2026年1月5日</p>
				<p> 第一行
					第二行 </p>
			</a>
		</li>
	</ul>
</div>`

	items, err := ParseAcademicNotifications(html, "https://jwc.ahut.edu.cn")

	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, "学业 通知", items[0].Title)
	require.Equal(t, "第一行 第二行", items[0].Content)
	require.Equal(t, "2026-01-05", items[0].Date)
	require.Equal(t, "https://jwc.ahut.edu.cn/info/123.htm", items[0].Url)
}

func TestParseSchoolNewsNormalizesAndResolvesItems(t *testing.T) {
	html := `
<ul class="p2_left_ul">
	<li>
		<a href="info/1001.htm">
			<span class="bt">  学校   要闻 </span>
			<span class="p2">2026年7月5日</span>
			<span class="zy"> 新闻
			摘要 </span>
		</a>
	</li>
</ul>`

	items, err := ParseSchoolNews(html, "https://news.ahut.edu.cn")

	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, "学校 要闻", items[0].Title)
	require.Equal(t, "新闻 摘要", items[0].Content)
	require.Equal(t, "2026-07-05", items[0].Date)
	require.Equal(t, "https://news.ahut.edu.cn/info/1001.htm", items[0].Url)
}

func TestParseArticleContentExtractsTitleAndResolvesRelativeURLs(t *testing.T) {
	html := `
<html>
	<head><title>  文章   标题  </title></head>
	<body>
		<div id="vsb_content">
			<p>正文</p>
			<img src="/images/a.png">
			<a href="detail.htm">详情</a>
		</div>
	</body>
</html>`

	content, err := ParseArticleContent(html, "https://news.ahut.edu.cn/info/1.htm")

	require.NoError(t, err)
	require.Equal(t, "文章 标题", content.Title)
	require.True(t, strings.Contains(content.Content, `src="https://news.ahut.edu.cn/images/a.png"`))
	require.True(t, strings.Contains(content.Content, `href="https://news.ahut.edu.cn/detail.htm"`))
}

func TestTextAndURLHelpers(t *testing.T) {
	require.Equal(t, "hello world", NormalizeText("  hello\n\tworld  "))
	require.Equal(t, "", NormalizeText(" \n\t "))
	require.Equal(t, "https://news.ahut.edu.cn", GetBaseURL("https://news.ahut.edu.cn/info/1.htm"))
	require.Equal(t, "https://news.ahut.edu.cn/images/a.png", ResolveURL("/images/a.png", "https://news.ahut.edu.cn"))
	require.Equal(t, "https://news.ahut.edu.cn/detail.htm", ResolveURL("detail.htm", "https://news.ahut.edu.cn"))
	require.Equal(t, "https://cdn.example/a.png", ResolveURL("https://cdn.example/a.png", "https://news.ahut.edu.cn"))
	require.Equal(t, "2026-01-05", FormatDate("2026年1月5日"))
	require.Equal(t, "2026/01/05", FormatDate("2026/01/05"))
}
