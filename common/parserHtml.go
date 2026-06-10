package common

import (
	"log"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/domye/campus/types"
)

func ParserJwxtGrades(htmlStr string) []types.JwxtGradeResponse {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlStr))
	if err != nil {
		log.Fatal(err)
	}

	var scoreList []types.JwxtGradeResponse
	doc.Find("#dataList tr:not(:first-child)").Each(func(i int, s *goquery.Selection) {
		td := s.Find("td")
		score := types.JwxtGradeResponse{
			SerialNumber: getText(td.Eq(0)),
			Term:         getText(td.Eq(1)),
			CourseCode:   getText(td.Eq(2)),
			CourseName:   getText(td.Eq(3)),
			GroupName:    getText(td.Eq(4)),
			Score:        getText(td.Eq(5).Find("a")),
			ScoreTag:     getText(td.Eq(6)),
			Credit:       getText(td.Eq(7)),
			TotalHours:   getText(td.Eq(8)),
			GPA:          getText(td.Eq(9)),
			RetakeTerm:   getText(td.Eq(10)),
			ExamMethod:   getText(td.Eq(11)),
			ExamType:     getText(td.Eq(12)),
			CourseAttr:   getText(td.Eq(13)),
			CourseNature: getText(td.Eq(14)),
			ElectiveType: getText(td.Eq(15)),
		}
		scoreList = append(scoreList, score)
	})

	return scoreList
}

func getText(s *goquery.Selection) string {
	return strings.TrimSpace(s.Text())
}

type ExamScheduleType int

const (
	CExamSchedule ExamScheduleType = iota
	DExamSchedule
)

func ParseExamSchedule(htmlStr string, examType ExamScheduleType) []types.JwxtExamScheduleResponse {
	htmlStr = strings.TrimSpace(htmlStr)
	if htmlStr == "" {
		return []types.JwxtExamScheduleResponse{}
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlStr))
	if err != nil {
		return []types.JwxtExamScheduleResponse{}
	}

	var list []types.JwxtExamScheduleResponse
	doc.Find("#dataList tr").Each(func(index int, tr *goquery.Selection) {
		if index == 0 {
			return
		}

		tds := tr.Find("td")
		if tds.Length() < 10 {
			return
		}

		var item types.JwxtExamScheduleResponse
		switch examType {
		case CExamSchedule:
			item = types.JwxtExamScheduleResponse{
				SerialNum:   getText(tds.Eq(0)),
				Campus:      getText(tds.Eq(1)),
				ExamCampus:  getText(tds.Eq(2)),
				ExamSession: getText(tds.Eq(3)),
				CourseCode:  getText(tds.Eq(4)),
				CourseName:  getText(tds.Eq(5)),
				Teacher:     getText(tds.Eq(6)),
				ExamTime:    getText(tds.Eq(7)),
				ExamRoom:    getText(tds.Eq(8)),
				SeatNum:     getText(tds.Eq(9)),
			}
		case DExamSchedule:
			item = types.JwxtExamScheduleResponse{
				ExamSession: tds.Eq(3).Text() + "周 周" + tds.Eq(4).Text(),
				CourseCode:  getText(tds.Eq(1)),
				CourseName:  getText(tds.Eq(2)),
				Teacher:     getText(tds.Eq(6)),
				ExamTime:    getText(tds.Eq(8)),
				ExamRoom:    getText(tds.Eq(7)),
				SeatNum:     getText(tds.Eq(9)),
			}
		}
		list = append(list, item)
	})

	return list
}

// ParseClassSchedule 解析强智教务课表HTML
func ParseClassSchedule(htmlStr string) ([]types.JwxtClassScheduleResponse, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlStr))
	if err != nil {
		return nil, err
	}

	var list []types.JwxtClassScheduleResponse
	weekdays := []string{"星期一", "星期二", "星期三", "星期四", "星期五", "星期六", "星期日"}
	semester := strings.TrimSpace(doc.Find("#xnxq01id option[selected]").Text())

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
				course := parseCourseBlock(block, weekdays[colIdx], section, semester)
				if course.CourseName != "" {
					list = append(list, course)
				}
			}
		})
	})

	return list, nil
}

// getCourseDivHtml 获取有效的课程div HTML内容
func getCourseDivHtml(td *goquery.Selection) string {
	var result string
	td.Find(".kbcontent").Each(func(i int, s *goquery.Selection) {
		if result != "" || s.HasClass("sykb1") || s.HasClass("sykb2") {
			return
		}
		text := strings.TrimSpace(s.Text())
		if text != "" && text != "\u00a0" {
			result, _ = s.Html()
		}
	})
	return result
}

// splitCourseBlocks 按分隔符拆分课程块
func splitCourseBlocks(html string) []string {
	html = strings.ReplaceAll(html, "----------------------", "---------------------")
	blocks := strings.Split(html, "---------------------")

	var result []string
	for _, block := range blocks {
		block = strings.TrimSuffix(strings.TrimSuffix(block, "<br>"), "<br/>")
		block = strings.TrimSpace(block)
		if block != "" {
			result = append(result, block)
		}
	}
	return result
}

// parseCourseBlock 解析单个课程块
func parseCourseBlock(html, weekday, section, semester string) types.JwxtClassScheduleResponse {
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

	return types.JwxtClassScheduleResponse{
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

// ParseJwxtWeeklySchedule 解析按日期查询的周课表HTML
func ParseJwxtWeeklySchedule(htmlStr string) []types.JwxtCourseItem {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlStr))
	if err != nil {
		return nil
	}

	var courses []types.JwxtCourseItem

	doc.Find("#tab1 tbody tr").Each(func(rowIdx int, tr *goquery.Selection) {
		tds := tr.Find("td")
		if tds.Length() < 8 {
			return
		}

		// 第一列：节次
		section := strings.TrimSpace(tds.Eq(0).Text())
		if pos := strings.Index(section, "\n"); pos != -1 {
			section = strings.TrimSpace(section[:pos])
		}

		// 第2-8列：星期一 ~ 星期日
		for dayIdx := 1; dayIdx <= 7; dayIdx++ {
			td := tds.Eq(dayIdx)
			td.Find("p").Each(func(_ int, p *goquery.Selection) {
				title, ok := p.Attr("title")
				if !ok || title == "" {
					return
				}
				item := parseWeeklyCourseTitle(title, dayIdx, section)
				if item.CourseName != "" {
					courses = append(courses, item)
				}
			})
		}
	})

	return courses
}

// parseWeeklyCourseTitle 解析周课表p标签title属性中的课程信息
func parseWeeklyCourseTitle(title string, dayOfWeek int, section string) types.JwxtCourseItem {
	item := types.JwxtCourseItem{
		DayOfWeek: dayOfWeek,
		Section:   section,
	}

	parts := strings.Split(title, "<br/>")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if !strings.Contains(part, "：") {
			continue
		}
		colonIdx := strings.Index(part, "：")
		key := part[:colonIdx]
		value := part[colonIdx+len("："):]

		switch key {
		case "课程名称":
			item.CourseName = value
		case "上课地点":
			item.ClassRoom = value
		}
	}

	return item
}
