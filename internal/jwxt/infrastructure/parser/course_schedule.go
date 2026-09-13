package parser

import (
	"bytes"
	"log"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/domye/campus/internal/jwxt/domain"
)

// weekdays 星期中文名（个人课表与实体课表共享）。
var weekdays = []string{"星期一", "星期二", "星期三", "星期四", "星期五", "星期六", "星期日"}

// ParseClassSchedule 解析强智教务课表 HTML bytes
func ParseClassSchedule(body []byte) ([]domain.JwxtClassScheduleResponse, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	var list []domain.JwxtClassScheduleResponse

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

			divHTML := getCourseDivHTML(td)
			if divHTML == "" {
				return
			}

			for _, block := range splitCourseBlocks(divHTML) {
				course := parseCourseBlock(block, weekdays[colIdx], section)
				if course.CourseName != "" {
					list = append(list, course)
				}
			}
		})
	})

	return list, nil
}

// getCourseDivHTML 获取第一个有效的非 sykb 课程 div HTML 内容（个人课表 .kbcontent）。
func getCourseDivHTML(td *goquery.Selection) string {
	var result string
	td.Find(".kbcontent").EachWithBreak(func(i int, s *goquery.Selection) bool {
		if s.HasClass("sykb1") || s.HasClass("sykb2") {
			return true
		}
		text := strings.TrimSpace(s.Text())
		if text != "" && text != "\u00a0" {
			var err error
			result, err = s.Html()
			if err != nil {
				log.Printf("getCourseDivHtml: Html() failed: %v", err)
			}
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

// parseCourseBlock 解析单个课程块（个人课表 <br/> 分隔 + <font title> 标签）。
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

// splitPlainLines 将单元格 HTML 归一为纯文本行：<br>/<br/> → 换行，去标签，去空行。
func splitPlainLines(html string) []string {
	plain := strings.ReplaceAll(html, "<br>", "\n")
	plain = strings.ReplaceAll(plain, "<br/>", "\n")

	var lines []string
	for _, l := range strings.Split(stripTagsAndEntities(plain), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			lines = append(lines, l)
		}
	}
	return lines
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
	switch {
	case strings.HasPrefix(rest, "'"):
		quote = "'"
	case strings.HasPrefix(rest, "\""):
		quote = "\""
	default:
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

// isWeekRangeLine 判断是否为周次行，如 (7-11周)、(14周)、(1-9,11周[双周])。
// 去首尾括号后应含“周”且不含“节”（排除节次行，如 (周)[01-02节]）。
func isWeekRangeLine(s string) bool {
	t := strings.TrimSpace(s)
	if !strings.HasPrefix(t, "(") {
		return false
	}
	t = strings.TrimSuffix(t, ")")
	t = strings.TrimPrefix(t, "(")
	return t != "" && strings.Contains(t, "周") && !strings.Contains(t, "节")
}
