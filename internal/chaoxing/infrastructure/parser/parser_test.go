package parser

import (
	"testing"

	"github.com/domye/campus/internal/chaoxing/domain"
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

// TestParseMyWorkRealChaoxingHtml 回归：真实学习通 stu-work 页面，
// aria-label 含 "剩余时间" 时课程名不应包含时间文本，time_left 应被提取。
func TestParseMyWorkRealChaoxingHtml(t *testing.T) {
	html := []byte(`<html><body>
	<ul class="nav">
	<li onclick="goTask(this);" data="https://mooc1-api.chaoxing.com/mooc-ans/android/mtaskmsgspecial?taskrefId=55163055">
		<div role="option">
			<p aria-hidden="true">新建作业20260907102456</p>
			<span class="status" aria-hidden="true">未提交</span>
			<span aria-hidden="true">《操作系统》</span>
			<span class="fr" aria-hidden="true">剩余281小时39分钟</span>
			<span aria-label="作业名称新建作业20260907102456作业状态未提交所属课程操作系统剩余时间剩余281小时39分钟"></span>
		</div>
	</li>
	<li onclick="goTask(this);" data="d2">
		<div role="option">
			<p aria-hidden="true">2026.09.04</p>
			<span class="status" aria-hidden="true">未提交</span>
			<span aria-hidden="true">《传感器原理》</span>
			<span aria-label="作业名称2026.09.04作业状态未提交所属课程传感器原理"></span>
		</div>
	</li>
	<li onclick="goTask(this);" data="d3">
		<div role="option">
			<p aria-hidden="true">专题三自测题</p>
			<span aria-hidden="true">已完成</span>
			<span aria-hidden="true">《2025-2...》</span>
			<span aria-label="作业名称专题三自测题作业状态已完成所属课程2025-2..."></span>
		</div>
	</li>
	</ul>
</body></html>`)

	result := ParseMyWork(html, true)

	require.Len(t, result, 3)

	// 操作系统：课程名不应含 "剩余时间"，time_left 应有值
	var osWorks []domain.ChaoxingWork
	for _, cw := range result {
		if cw.Name == "操作系统" {
			osWorks = cw.Works
		}
	}
	require.Len(t, osWorks, 1)
	require.Equal(t, "新建作业20260907102456", osWorks[0].WorkName)
	require.Equal(t, "未提交", osWorks[0].WorkStatus)
	require.Equal(t, "剩余281小时39分钟", osWorks[0].TimeLeft)

	// 传感器原理：无剩余时间
	var sensorWorks []domain.ChaoxingWork
	for _, cw := range result {
		if cw.Name == "传感器原理" {
			sensorWorks = cw.Works
		}
	}
	require.Len(t, sensorWorks, 1)
	require.Equal(t, "", sensorWorks[0].TimeLeft)

	// 2025-2...：课程名不应含多余文本
	var shortenedWorks []domain.ChaoxingWork
	for _, cw := range result {
		if cw.Name == "2025-2..." {
			shortenedWorks = cw.Works
		}
	}
	require.Len(t, shortenedWorks, 1)
}

// TestParseMyWorkExtractsTimeFromFrSpan 回归：aria-label 无时间时，从 <span class="fr"> 后备提取。
func TestParseMyWorkExtractsTimeFromFrSpan(t *testing.T) {
	html := []byte(`<html><body><ul>
	<li onclick="goTask(this);" data="d1">
		<div>
			<p>作业A</p>
			<span aria-hidden="true">未提交</span>
			<span>《数学》</span>
			<span class="fr">剩余48小时</span>
		</div>
	</li>
	</ul></body></html>`)

	result := ParseMyWork(html, true)

	require.Len(t, result, 1)
	require.Equal(t, "数学", result[0].Name)
	require.Equal(t, "剩余48小时", result[0].Works[0].TimeLeft)
}
