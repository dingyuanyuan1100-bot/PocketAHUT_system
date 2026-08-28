package parser

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// fixturePath 返回真实响应样本文件的绝对路径。
// 样本位于仓库根 testdata/ 下，抓自教务系统真实响应。
func fixturePath(name string) string {
	return filepath.Join("..", "..", "..", "..", "testdata", name)
}

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(fixturePath(name))
	require.NoError(t, err)
	return b
}

// TestParseScheduleTable_Class 班级课表：行表头=班级名，4行单元格（课程名班级/教师/周次/教室）。
func TestParseScheduleTable_Class(t *testing.T) {
	items, err := ParseScheduleTable(readFixture(t, "fixture-class.html"))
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
	items, err := ParseScheduleTable(readFixture(t, "fixture-teacher.html"))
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
	items, err := ParseScheduleTable(readFixture(t, "fixture-kc.html"))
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
	items, err := ParseScheduleTable(readFixture(t, "fixture-classroom.html"))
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
