package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseCourseListExtractsAttributesAndNames(t *testing.T) {
	html := []byte(`<html><body>
		<ul>
			<li courseId="1001" clazzId="2001" personId="3001" onclick="goCourse(this);"><span class="course-name" title="高等数学">高等数学</span></li>
			<li courseId="1002" clazzId="2002" personId="3002"><span class="course-name" title="大学英语">大学英语</span></li>
		</ul>
	</body></html>`)

	courses, err := ParseCourseList(html)

	require.NoError(t, err)
	require.Len(t, courses, 2)
	require.Equal(t, "1001", courses[0].CourseID)
	require.Equal(t, "2001", courses[0].ClazzID)
	require.Equal(t, "3001", courses[0].CPI)
	require.Equal(t, "高等数学", courses[0].Name)
	require.Equal(t, "大学英语", courses[1].Name)
}

func TestParseMyWorkGroupsByCourseAndFiltersUnsubmitted(t *testing.T) {
	html := []byte(`<html><body><ul>
		<li onclick="goTask(this);" data="d1">
			<a aria-label="作业名称第一章习题作业状态未提交所属课程高等数学">第一章习题</a>
			<p>第一章习题</p><span aria-hidden="true">未提交</span>
		</li>
		<li onclick="goTask(this);" data="d2">
			<a aria-label="作业名称第二章练习作业状态已提交所属课程高等数学">第二章练习</a>
			<p>第二章练习</p><span aria-hidden="true">已提交</span>
		</li>
		<li onclick="goTask(this);" data="d3">
			<a aria-label="作业名称听力作业作业状态未交所属课程大学英语">听力作业</a>
			<p>听力作业</p><span aria-hidden="true">未交</span>
		</li>
	</ul></body></html>`)

	// 过滤模式：仅未提交/未交
	result := ParseMyWork(html, false)

	require.Len(t, result, 2)
	byName := make(map[string]int)
	for _, cw := range result {
		byName[cw.Name] = len(cw.Works)
	}
	require.Equal(t, 1, byName["高等数学"])
	require.Equal(t, 1, byName["大学英语"])

	// 不过滤模式：全部保留
	all := ParseMyWork(html, true)
	require.Len(t, all, 2)
	total := 0
	for _, cw := range all {
		total += len(cw.Works)
	}
	require.Equal(t, 3, total)
}

func TestParseMyWorkFallsBackToHtmlStructureWhenAriaLabelMissing(t *testing.T) {
	html := []byte(`<html><body><ul>
		<li onclick="goTask(this);" data="d1">
			<p>第三章作业</p><span aria-hidden="true">未交</span><span>《线性代数》</span>
		</li>
	</ul></body></html>`)

	result := ParseMyWork(html, false)

	require.Len(t, result, 1)
	require.Equal(t, "线性代数", result[0].Name)
	require.Equal(t, "第三章作业", result[0].Works[0].WorkName)
	require.Equal(t, "未交", result[0].Works[0].WorkStatus)
}

func TestParseTaskListExtractsRefIdNameAndStatus(t *testing.T) {
	html := []byte(`<html><body><ul>
		<li onclick="goTask(this);" data="x" data1="53952991">
			<div role="text"><p>第六章 客观选择题</p><span>未交</span></div>
		</li>
		<li onclick="goTask(this);" data="y" data1="53952992">
			<div role="text"><p>第七章 简答题</p><span>已交</span></div>
		</li>
		<li onclick="goTask(this);" data="z" data1="53952993">
			<div role="text"><span>只有状态没有标题</span></div>
		</li>
	</ul></body></html>`)

	works, err := ParseTaskList(html)

	require.NoError(t, err)
	require.Len(t, works, 2)
	require.Equal(t, "53952991", works[0].TaskRefID)
	require.Equal(t, "第六章 客观选择题", works[0].WorkName)
	require.Equal(t, "未交", works[0].WorkStatus)
	require.Equal(t, "第七章 简答题", works[1].WorkName)
}

func TestParseTaskListReturnsEmptyWhenNoTasks(t *testing.T) {
	html := []byte(`<html><body><div class="empty">暂无作业</div></body></html>`)

	works, err := ParseTaskList(html)

	require.NoError(t, err)
	require.Empty(t, works)
}

// TestParseTaskListAcceptsEquivalentOnclickWithoutSemicolon 回归：onclick 末尾分号不是作业项语义的一部分。
func TestParseTaskListAcceptsEquivalentOnclickWithoutSemicolon(t *testing.T) {
	html := []byte(`<html><body><ul>
		<li onclick="goTask(this)" data1="53952991">
			<div role="text"><p>第六章 客观选择题</p><span>未交</span></div>
		</li>
	</ul></body></html>`)

	works, err := ParseTaskList(html)

	require.NoError(t, err)
	require.Len(t, works, 1)
	require.Equal(t, "53952991", works[0].TaskRefID)
}

// TestParseMyWorkAcceptsEquivalentOnclickWhitespace 回归：等价 onclick 的首尾空白/分号变化不应使真实作业静默消失。
func TestParseMyWorkAcceptsEquivalentOnclickWhitespace(t *testing.T) {
	html := []byte(`<html><body><ul>
		<li onclick=" goTask(this) " data="d1">
			<a aria-label="作业名称第一章习题作业状态未提交所属课程高等数学">第一章习题</a>
		</li>
	</ul></body></html>`)

	result := ParseMyWork(html, true)

	require.Len(t, result, 1)
	require.Equal(t, "高等数学", result[0].Name)
	require.Len(t, result[0].Works, 1)
}

// TestParseTaskListRejectsDifferentOnclickHandler 确保兼容性放宽不会把其他 onclick 项误当作作业。
func TestParseTaskListRejectsDifferentOnclickHandler(t *testing.T) {
	html := []byte(`<html><body><ul>
		<li onclick="goTask(other)" data1="wrong"><p>不应被解析</p><span>未交</span></li>
		<li onclick="goTask(this);" data1="right"><p>应被解析</p><span>未交</span></li>
	</ul></body></html>`)

	works, err := ParseTaskList(html)

	require.NoError(t, err)
	require.Len(t, works, 1)
	require.Equal(t, "right", works[0].TaskRefID)
}
