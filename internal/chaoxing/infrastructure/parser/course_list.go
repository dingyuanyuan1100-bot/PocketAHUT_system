package parser

import (
	"regexp"
	"strings"

	"github.com/domye/campus/internal/chaoxing/domain"
)

var (
	courseAttrRe = regexp.MustCompile(`<li[^>]*courseId="(\d+)"[^>]*clazzId="(\d+)"[^>]*personId="(\d+)"`)
	courseNameRe = regexp.MustCompile(`<span[^>]*class="[^"]*course-name[^"]*"[^>]*title="([^"]*)"`)
)

// ParseCourseList 从课程列表 HTML 中提取课程信息。
func ParseCourseList(html []byte) ([]domain.ChaoxingCourse, error) {
	s := string(html)

	attrMatches := courseAttrRe.FindAllStringSubmatch(s, -1)
	nameMatches := courseNameRe.FindAllStringSubmatch(s, -1)

	courses := make([]domain.ChaoxingCourse, 0, len(attrMatches))
	for i, m := range attrMatches {
		name := ""
		if i < len(nameMatches) {
			name = strings.TrimSpace(nameMatches[i][1])
		}
		courses = append(courses, domain.ChaoxingCourse{
			CourseID: m[1],
			ClazzID:  m[2],
			CPI:      m[3],
			Name:     name,
		})
	}

	return courses, nil
}
