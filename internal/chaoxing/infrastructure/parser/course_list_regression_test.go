package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestParseCourseListFallsBackToVisibleName 回归：title 是可选展示属性，缺失时不应把可见课程名静默变为空串。
func TestParseCourseListFallsBackToVisibleName(t *testing.T) {
	html := []byte(`<html><body><ul>
		<li courseId="1001" clazzId="2001" personId="3001">
			<span class="course-name">高等数学</span>
		</li>
	</ul></body></html>`)

	courses, err := ParseCourseList(html)

	require.NoError(t, err)
	require.Len(t, courses, 1)
	require.Equal(t, "高等数学", courses[0].Name)
}
