package parser

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/domye/campus/internal/jwxt/domain"
)

// ParseExamSchedule 解析考试安排 HTML
// examType 为 CExamSchedule（正考）或 DExamSchedule（补考）
func ParseExamSchedule(htmlStr string, examType domain.ExamScheduleType) ([]domain.JwxtExamScheduleResponse, error) {
	htmlStr = strings.TrimSpace(htmlStr)
	if htmlStr == "" {
		return nil, nil
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlStr))
	if err != nil {
		return nil, err
	}

	var list []domain.JwxtExamScheduleResponse
	doc.Find("#dataList tr").Each(func(index int, tr *goquery.Selection) {
		if index == 0 {
			return
		}

		tds := tr.Find("td")
		if tds.Length() < 10 {
			return
		}

		var item domain.JwxtExamScheduleResponse
		switch examType {
		case domain.CExamSchedule:
			item = domain.JwxtExamScheduleResponse{
				CourseName: getText(tds.Eq(5)),
				Teacher:    getText(tds.Eq(6)),
				ExamTime:   getText(tds.Eq(7)),
				ExamRoom:   getText(tds.Eq(8)),
				SeatNum:    getText(tds.Eq(9)),
			}
		case domain.DExamSchedule:
			item = domain.JwxtExamScheduleResponse{
				CourseName: getText(tds.Eq(2)),
				Teacher:    getText(tds.Eq(6)),
				ExamTime:   getText(tds.Eq(8)),
				ExamRoom:   getText(tds.Eq(7)),
				SeatNum:    getText(tds.Eq(9)),
			}
		}
		list = append(list, item)
	})

	return list, nil
}

// ParseClassSchedule 解析强智教务课表HTML
func ParseClassSchedule(htmlStr string) ([]domain.JwxtClassScheduleResponse, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlStr))
	if err != nil {
		return nil, err
	}

	var list []domain.JwxtClassScheduleResponse
	weekdays := []string{"星期一", "星期二", "星期三", "星期四", "星期五", "星期六", "星期日"}

	doc.Find("#kbtable tr").Each(func(rowIdx int, row *goquery.Selection) {
		if rowIdx == 0 {
			return
		}

		section := strings.TrimSpace(row.Find("th").First().Text())
		if !strings.Contains(section, "第") || strings.Contains(section, "备注") {
			return
		}

		row.Find("td").Each(func(colIdx int, td *goquery.Selection) {
			if colIdx >= len(weekdays) {
				return
			}

			divHtml := getCourseDivHtml(td)
			if divHtml == "" {
				return
			}

			for _, block := range splitCourseBlocks(divHtml) {
				course := parseCourseBlock(block, weekdays[colIdx], section)
				if course.CourseName != "" {
					list = append(list, course)
				}
			}
		})
	})

	return list, nil
}

// getCourseDivHtml 获取第一个有效的非 sykb 课程 div HTML 内容
func getCourseDivHtml(td *goquery.Selection) string {
	var result string
	td.Find(".kbcontent").EachWithBreak(func(i int, s *goquery.Selection) bool {
		if s.HasClass("sykb1") || s.HasClass("sykb2") {
			return true
		}
		text := strings.TrimSpace(s.Text())
		if text != "" && text != "\u00a0" {
			result, _ = s.Html()
			return false
		}
		return true
	})
	return result
}

// splitCourseBlocks 按分隔符拆分课程块
func splitCourseBlocks(html string) []string {
	html = strings.ReplaceAll(html, "----------------------", "---------------------")
	blocks := strings.Split(html, "---------------------")

	var result []string
	for _, block := range blocks {
		block = strings.TrimSuffix(block, "<br>")
		block = strings.TrimSuffix(block, "<br/>")
		block = strings.TrimSpace(block)
		if block != "" {
			result = append(result, block)
		}
	}
	return result
}

// parseCourseBlock 解析单个课程块
func parseCourseBlock(html, weekday, section string) domain.JwxtClassScheduleResponse {
	html = strings.ReplaceAll(html, "<br>", "<br/>")
	lines := strings.Split(html, "<br/>")

	var courseName, teacher, weekRange, classroom string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		line = strings.ReplaceAll(line, "&nbsp;", " ")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if strings.Contains(line, "<font title=") {
			title, text := extractFontInfo(line)
			switch title {
			case "老师":
				teacher = text
			case "周次(节次)":
				weekRange = extractWeekOnly(text)
			case "教室":
				classroom = text
			}
			continue
		}

		if courseName == "" {
			courseName = stripTagsAndEntities(line)
		}
	}

	return domain.JwxtClassScheduleResponse{
		CourseName: courseName,
		Teacher:    teacher,
		Weekday:    weekday,
		Section:    section,
		WeekRange:  weekRange,
		ClassRoom:  classroom,
	}
}

// stripTagsAndEntities 去除HTML标签和实体
func stripTagsAndEntities(s string) string {
	var result strings.Builder
	inTag := false
	for _, r := range s {
		if r == '<' {
			inTag = true
			continue
		}
		if r == '>' {
			inTag = false
			continue
		}
		if !inTag {
			result.WriteRune(r)
		}
	}
	text := strings.TrimSpace(result.String())
	text = strings.ReplaceAll(text, "&nbsp;", " ")
	text = strings.ReplaceAll(text, "&nbsp", " ")
	return strings.TrimSpace(text)
}

// extractWeekOnly 从周次文本中提取纯周次，如 "1-9,11(周)[09-10-11节]" -> "1-9,11"
func extractWeekOnly(s string) string {
	idx := strings.Index(s, "(周)")
	if idx == -1 {
		return s
	}
	return strings.TrimSpace(s[:idx])
}

// extractFontInfo 提取font标签的title和文本内容
func extractFontInfo(html string) (title, text string) {
	titleIdx := strings.Index(html, "title=")
	if titleIdx == -1 {
		return "", ""
	}

	rest := html[titleIdx+6:]
	var quote string
	if strings.HasPrefix(rest, "'") {
		quote = "'"
	} else if strings.HasPrefix(rest, "\"") {
		quote = "\""
	} else {
		return "", ""
	}

	rest = rest[1:]
	endIdx := strings.Index(rest, quote)
	if endIdx == -1 {
		return "", ""
	}
	title = rest[:endIdx]

	gtIdx := strings.Index(rest, ">")
	if gtIdx != -1 {
		textRest := rest[gtIdx+1:]
		ltIdx := strings.Index(textRest, "<")
		if ltIdx != -1 {
			text = strings.TrimSpace(textRest[:ltIdx])
		}
	}
	return title, text
}
