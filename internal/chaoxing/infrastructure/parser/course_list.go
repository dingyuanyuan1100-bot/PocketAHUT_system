package parser

import (
	"strings"

	"github.com/domye/campus/internal/chaoxing/domain"
	"github.com/PuerkitoBio/goquery"
)

// ParseCourseList 从课程列表 HTML 中提取课程信息。
func ParseCourseList(html []byte) ([]domain.ChaoxingCourse, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(html)))
	if err != nil {
		return nil, err
	}

	courses := make([]domain.ChaoxingCourse, 0)
	doc.Find(`li[courseid]`).Each(func(_ int, sel *goquery.Selection) {
		// HTML5 解析器将属性名归一化为小写（courseId → courseid）
		courseID, _ := sel.Attr("courseid")
		clazzID, _ := sel.Attr("clazzid")
		personID, _ := sel.Attr("personid")
		if courseID == "" || clazzID == "" || personID == "" {
			return
		}
		name := strings.TrimSpace(sel.Find(`span[class*="course-name"]`).AttrOr("title", ""))
		courses = append(courses, domain.ChaoxingCourse{
			CourseID: courseID,
			ClazzID:  clazzID,
			CPI:      personID,
			Name:     name,
		})
	})

	return courses, nil
}
