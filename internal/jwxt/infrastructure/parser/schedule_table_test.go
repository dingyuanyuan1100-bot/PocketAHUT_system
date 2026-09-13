package parser

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// scheduleGridHTML 构造「实体 × 节次」课表网格 HTML（与教务 kbtable 结构一致）。
// 表头两行 + 一行数据；cells 的 key 为节次格索引（weekdayIdx*6+groupIdx，0..41），
// value 为 .kbcontent1 内以 <br> 分隔的单元格内容。
func scheduleGridHTML(entity string, cells map[int]string) string {
	var sb strings.Builder
	sb.WriteString(`<table id="kbtable"><tr><th></th>`)
	for i := 0; i < 7; i++ {
		sb.WriteString(`<th colspan="6">` + weekdays[i] + `</th>`)
	}
	sb.WriteString(`</tr><tr><td>实体\节次</td>`)
	for i := 0; i < 42; i++ {
		sb.WriteString("<td></td>")
	}
	sb.WriteString(`</tr><tr><td>` + entity + `</td>`)
	for c := 0; c < 42; c++ {
		if content, ok := cells[c]; ok {
			sb.WriteString(`<td><div class="kbcontent1">` + content + `</div></td>`)
		} else {
			sb.WriteString("<td></td>")
		}
	}
	sb.WriteString("</tr></table>")
	return sb.String()
}

// TestParseScheduleTable_Class 班级课表：行表头=班级名，4行单元格（课程名班级/教师/周次/教室）。
func TestParseScheduleTable_Class(t *testing.T) {
	body := scheduleGridHTML("贸242", map[int]string{
		4: "财政学贸242<br>马为彪<br>(1-11周)<br>东教D302", // 星期一 · 第9,10,11节
	})
	items, err := ParseScheduleTable([]byte(body))
	require.NoError(t, err)
	require.NotEmpty(t, items)

	first := items[0]
	require.Equal(t, "贸242", first.EntityName)
	require.Equal(t, "星期一", first.Weekday)
	require.Equal(t, "第9,10,11节", first.Section)
	require.Equal(t, "财政学贸242", first.CourseName)
	require.Equal(t, "马为彪", first.Teacher)
	require.Equal(t, "1-11周", first.WeekRange)
	require.Equal(t, "东教D302", first.ClassRoom)
}

// TestParseScheduleTable_Teacher 教师课表：行表头=教师名。
func TestParseScheduleTable_Teacher(t *testing.T) {
	body := scheduleGridHTML("俞超", map[int]string{
		0: "大学英语A1<br>俞超<br>(1-16周)<br>教三南301", // 星期一 · 第1,2节
		1: "大学英语A2<br>俞超<br>(3-8周)<br>教三南302",  // 星期一 · 第3,4节
	})
	items, err := ParseScheduleTable([]byte(body))
	require.NoError(t, err)
	require.NotEmpty(t, items)

	for _, it := range items {
		require.Equal(t, "俞超", it.EntityName)
		require.NotEmpty(t, it.CourseName)
		require.Equal(t, "俞超", it.Teacher)
		require.NotEmpty(t, it.ClassRoom)
	}
}

// TestParseScheduleTable_Course 课程课表：5行单元格（课程名/班级名/教师/周次/教室）。
func TestParseScheduleTable_Course(t *testing.T) {
	body := scheduleGridHTML("人格心理学", map[int]string{
		38: "人格心理学<br>242班<br>俞超<br>(7-11周)<br>教三南405", // 星期日 · 第5,6节
	})
	items, err := ParseScheduleTable([]byte(body))
	require.NoError(t, err)
	require.NotEmpty(t, items)

	first := items[0]
	require.Equal(t, "人格心理学", first.EntityName)
	require.Equal(t, "星期日", first.Weekday)
	require.Equal(t, "第5,6节", first.Section)
	require.Equal(t, "人格心理学", first.CourseName)
	require.Equal(t, "俞超", first.Teacher)
	require.Equal(t, "7-11周", first.WeekRange)
	require.Equal(t, "教三南405", first.ClassRoom)
}

// TestParseScheduleTable_Classroom 教室课表：4行单元格（课程名教师/周次/班级列表/教室）。
func TestParseScheduleTable_Classroom(t *testing.T) {
	body := scheduleGridHTML("教三南102", map[int]string{
		0: "概率论与数理统计C许武玲<br>(1-16周)<br>能[251-254]班<br>教三南102", // 星期一 · 第1,2节
	})
	items, err := ParseScheduleTable([]byte(body))
	require.NoError(t, err)
	require.NotEmpty(t, items)

	first := items[0]
	require.Equal(t, "教三南102", first.EntityName)
	require.Equal(t, "星期一", first.Weekday)
	require.Equal(t, "第1,2节", first.Section)
	require.Equal(t, "概率论与数理统计C", first.CourseName)
	require.Equal(t, "许武玲", first.Teacher)
	require.Equal(t, "1-16周", first.WeekRange)
	require.Equal(t, "教三南102", first.ClassRoom)
	require.Equal(t, "能[251-254]班", first.ClassNames)
}

// TestParseScheduleTable_Classroom5 教室课表 5 行变体：课程名/教师/周次/班级列表/教室。
// 真实样本：大学生心理健康教育1 / 费白露 / (9周) / 机[261-265]班 / 教三南103
func TestParseScheduleTable_Classroom5(t *testing.T) {
	// 表头 2 行：行0=星期，行1=节次组映射；数据行：行表头 + 1 个 5 行变体单元格。
	// 单元格内容含真实换行（与教务系统响应一致）。
	body := "<table id=\"kbtable\"><tr><th></th><th colspan=\"6\">星期一</th></tr><tr><td>教室\\节次</td><td>0102</td><td>0304</td></tr><tr><td>教三南103</td><td><div class=\"kbcontent1\">大学生心理健康教育1<br>费白露\n(9周)<br>\n机[261-265]班\n<br>教三南103\n</div></td><td></td></tr></table>"
	body = strings.ReplaceAll(body, "\\n", "\n")
	items, err := ParseScheduleTable([]byte(body))
	require.NoError(t, err)
	require.Len(t, items, 1)
	it := items[0]
	require.Equal(t, "教三南103", it.EntityName)
	require.Equal(t, "大学生心理健康教育1", it.CourseName)
	require.Equal(t, "费白露", it.Teacher)
	require.Equal(t, "9周", it.WeekRange)
	require.Equal(t, "机[261-265]班", it.ClassNames)
	require.Equal(t, "教三南103", it.ClassRoom)
}

// TestIsWeekRangeLine_WithBracket 周次行变体：含 [双周] 标注应被识别。
func TestIsWeekRangeLine_WithBracket(t *testing.T) {
	require.True(t, isWeekRangeLine("(7-11周)"))
	require.True(t, isWeekRangeLine("(14周)"))
	require.True(t, isWeekRangeLine("(1-9,11周[双周])"))
	require.False(t, isWeekRangeLine("(周)[01-02节]"))
	require.False(t, isWeekRangeLine("李四"))
	require.False(t, isWeekRangeLine("班[251-254]班"))
}

// TestParseIdleClassrooms 验证空教室解析：周一第1,2节，东教一北101有课、东教一北102空闲。
func TestParseIdleClassrooms(t *testing.T) {
	body := []byte(`<html><body><table id="kbtable">
<tr><th></th><th colspan="6">星期一</th></tr>
<tr><td>教室\\节次</td><td>0102</td><td>0304</td><td>0506</td><td>0708</td><td>091011</td><td>12</td></tr>
<tr><td>东教一北101</td><td><div class="kbcontent1">高等数学张三<br>(1-16周)<br>241班<br>东教一北101</div></td><td></td><td></td><td></td><td></td><td></td></tr>
<tr><td>东教一北102</td><td></td><td></td><td></td><td></td><td></td><td></td></tr>
</table></body></html>`)

	rooms, err := ParseIdleClassrooms(body, "星期一", "0102", 0)
	require.NoError(t, err)
	require.Len(t, rooms, 1)
	require.Equal(t, "东教一北102", rooms[0])
}

// TestParseIdleClassrooms_WeekFilter 周次过滤：课程在1-8周，第10周应视为空闲。
func TestParseIdleClassrooms_WeekFilter(t *testing.T) {
	body := []byte(`<html><body><table id="kbtable">
<tr><th></th><th colspan="6">星期一</th></tr>
<tr><td>教室\\节次</td><td>0102</td><td>0304</td></tr>
<tr><td>教室A</td><td><div class="kbcontent1">课程A<br>(1-8周)<br>A班<br>教室A</div></td><td></td></tr>
</table></body></html>`)

	// 第5周在1-8周范围内，应被占用
	rooms, err := ParseIdleClassrooms(body, "星期一", "0102", 5)
	require.NoError(t, err)
	require.Empty(t, rooms)

	// 第10周不在1-8周范围内，应视为空闲
	rooms, err = ParseIdleClassrooms(body, "星期一", "0102", 10)
	require.NoError(t, err)
	require.Len(t, rooms, 1)
	require.Equal(t, "教室A", rooms[0])
}

// TestParseIdleClassrooms_SingleWeek 单周次：(9周) 只在第9周占用。
func TestParseIdleClassrooms_SingleWeek(t *testing.T) {
	body := []byte(`<html><body><table id="kbtable">
<tr><th></th><th colspan="6">星期一</th></tr>
<tr><td>教室\\节次</td><td>0102</td><td>0304</td></tr>
<tr><td>教室A</td><td><div class="kbcontent1">课程A<br>(9周)<br>A班<br>教室A</div></td><td></td></tr>
</table></body></html>`)

	rooms, err := ParseIdleClassrooms(body, "星期一", "0102", 9)
	require.NoError(t, err)
	require.Empty(t, rooms)

	rooms, err = ParseIdleClassrooms(body, "星期一", "0102", 8)
	require.NoError(t, err)
	require.Len(t, rooms, 1)
}

// TestParseIdleClassrooms_DoubleWeek 双周次：(1-8周[双周]) 只在偶数周占用。
func TestParseIdleClassrooms_DoubleWeek(t *testing.T) {
	body := []byte(`<html><body><table id="kbtable">
<tr><th></th><th colspan="6">星期一</th></tr>
<tr><td>教室\\节次</td><td>0102</td><td>0304</td></tr>
<tr><td>教室A</td><td><div class="kbcontent1">课程A<br>(1-8周[双周])<br>A班<br>教室A</div></td><td></td></tr>
</table></body></html>`)

	// 第4周（偶数）在范围内，应被占用
	rooms, err := ParseIdleClassrooms(body, "星期一", "0102", 4)
	require.NoError(t, err)
	require.Empty(t, rooms)

	// 第3周（奇数）不在双周范围内，应视为空闲
	rooms, err = ParseIdleClassrooms(body, "星期一", "0102", 3)
	require.NoError(t, err)
	require.Len(t, rooms, 1)
}

// TestSplitCourseTeacher 教室课表教师拆分：仅当课程名含非中文（级别字母/数字）时才拆分。
func TestSplitCourseTeacher(t *testing.T) {
	course, teacher := splitCourseTeacher("高等数学A1刘延年")
	require.Equal(t, "高等数学A1", course)
	require.Equal(t, "刘延年", teacher)

	// 纯中文课程名 + 教师，无法可靠区分 → 不拆，避免误拆。
	course, teacher = splitCourseTeacher("大学英语张伟")
	require.Equal(t, "大学英语张伟", course)
	require.Equal(t, "", teacher)
}

// ---------- 周次解析 ----------

// TestParseWeekRange 基本周次范围解析。
func TestParseWeekRange(t *testing.T) {
	require.True(t, parseWeekRange("(1-16周)", 5))
	require.True(t, parseWeekRange("(1-16周)", 1))
	require.True(t, parseWeekRange("(1-16周)", 16))
	require.False(t, parseWeekRange("(1-16周)", 0))
	require.False(t, parseWeekRange("(1-16周)", 17))
}

// TestParseWeekRange_Single 单周次。(9周)。
func TestParseWeekRange_Single(t *testing.T) {
	require.True(t, parseWeekRange("(9周)", 9))
	require.False(t, parseWeekRange("(9周)", 8))
}

// TestParseWeekRange_DoubleWeek 双周。(1-8周[双周])。
func TestParseWeekRange_DoubleWeek(t *testing.T) {
	require.True(t, parseWeekRange("(1-8周[双周])", 2))
	require.True(t, parseWeekRange("(1-8周[双周])", 8))
	require.False(t, parseWeekRange("(1-8周[双周])", 3))
}

// TestParseWeekRange_SingleWeek 单周。(1-8周[单周])。
func TestParseWeekRange_SingleWeek(t *testing.T) {
	require.True(t, parseWeekRange("(1-8周[单周])", 1))
	require.False(t, parseWeekRange("(1-8周[单周])", 2))
}

// TestParseWeekRange_Comma 逗号分隔。(1-9,11周)。
func TestParseWeekRange_Comma(t *testing.T) {
	require.True(t, parseWeekRange("(1-9,11周)", 5))
	require.True(t, parseWeekRange("(1-9,11周)", 11))
	require.False(t, parseWeekRange("(1-9,11周)", 10))
}

// ---------- 节次范围解析 ----------

// TestParseSectionRange 各种格式的节次范围解析。
func TestParseSectionRange(t *testing.T) {
	from, to := parseSectionRange("0102")
	require.Equal(t, 1, from)
	require.Equal(t, 2, to)

	from, to = parseSectionRange("01-11")
	require.Equal(t, 1, from)
	require.Equal(t, 11, to)

	from, to = parseSectionRange("0104")
	require.Equal(t, 1, from)
	require.Equal(t, 4, to)

	from, to = parseSectionRange("12")
	require.Equal(t, 12, from)
	require.Equal(t, 12, to)

	from, to = parseSectionRange("091011")
	require.Equal(t, 9, from)
	require.Equal(t, 11, to)
}

// TestParseIdleClassrooms_SectionRange 节次范围查询：0104 = 第1-4节全空才算空。
func TestParseIdleClassrooms_SectionRange(t *testing.T) {
	body := []byte(`<html><body><table id="kbtable">
<tr><th></th><th colspan="6">星期一</th></tr>
<tr><td>教室\\节次</td><td>0102</td><td>0304</td><td>0506</td><td>0708</td><td>091011</td><td>12</td></tr>
<tr><td>教室A</td><td></td><td><div class="kbcontent1">课程A<br>(1-16周)<br>A班<br>教室A</div></td><td></td><td></td><td></td><td></td></tr>
<tr><td>教室B</td><td></td><td></td><td></td><td></td><td></td><td></td></tr>
</table></body></html>`)

	// 0104 范围：教室A在0304有课，不算空
	rooms, err := ParseIdleClassrooms(body, "星期一", "0104", 5)
	require.NoError(t, err)
	require.Len(t, rooms, 1)
	require.Equal(t, "教室B", rooms[0])

	// 仅0102：教室A在0102空闲
	rooms, err = ParseIdleClassrooms(body, "星期一", "0102", 5)
	require.NoError(t, err)
	require.Len(t, rooms, 2) // 教室A和教室B都空
}

// TestParseIdleClassrooms_MalformedCourseBlockFailsClosed verifies that a
// truncated upstream course block is never reported as an idle room. The
// presence of .kbcontent1 proves the slot is occupied, while a missing week
// range means the parser cannot safely prove that it is outside currentWeek.
func TestParseIdleClassrooms_MalformedCourseBlockFailsClosed(t *testing.T) {
	body := []byte(`<html><body><table id="kbtable">
<tr><th></th><th colspan="6">星期一</th></tr>
<tr><td>教室\\节次</td><td>0102</td><td>0304</td></tr>
<tr><td>教室A</td><td><div class="kbcontent1">课程A<br>A班<br>教室A</div></td><td></td></tr>
</table></body></html>`)

	rooms, err := ParseIdleClassrooms(body, "星期一", "0102", 5)
	require.NoError(t, err)
	require.Empty(t, rooms, "malformed occupied cell must fail closed instead of being reported idle")
}

// TestParseIdleClassrooms_FullWidthCommaWeekList keeps Chinese punctuation
// from turning a known occupied week into a false idle result.
func TestParseIdleClassrooms_FullWidthCommaWeekList(t *testing.T) {
	body := []byte(`<html><body><table id="kbtable">
<tr><th></th><th colspan="6">星期一</th></tr>
<tr><td>教室\\节次</td><td>0102</td><td>0304</td></tr>
<tr><td>教室A</td><td><div class="kbcontent1">课程A<br>(1，3，5周)<br>A班<br>教室A</div></td><td></td></tr>
</table></body></html>`)

	rooms, err := ParseIdleClassrooms(body, "星期一", "0102", 3)
	require.NoError(t, err)
	require.Empty(t, rooms, "full-width comma week list must keep week 3 occupied")
}

// TestParseScheduleTable_ExtraTrailingColumnDoesNotPanic verifies that an
// upstream table extension after the fixed 7x6 grid cannot index past weekdays.
func TestParseScheduleTable_ExtraTrailingColumnDoesNotPanic(t *testing.T) {
	body := strings.Replace(
		scheduleGridHTML("教室A", nil),
		"</tr></table>",
		`<td><div class="kbcontent1">课程A<br>(1-16周)<br>A班<br>教室A</div></td></tr></table>`,
		1,
	)

	require.NotPanics(t, func() {
		items, err := ParseScheduleTable([]byte(body))
		require.NoError(t, err)
		require.Empty(t, items, "unsupported trailing column should be ignored")
	})
}
