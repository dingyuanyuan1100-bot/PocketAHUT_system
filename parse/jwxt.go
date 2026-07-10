package parse

import (
	"fmt"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/domye/campus/types"
)

// getText 提取 goquery Selection 的纯文本并去除首尾空白
func getText(s *goquery.Selection) string {
	return strings.TrimSpace(s.Text())
}

// extractQueryParam 从 URL 中提取指定查询参数的值
func extractQueryParam(url, param string) string {
	prefix := param + "="
	idx := strings.Index(url, prefix)
	if idx == -1 {
		return ""
	}
	start := idx + len(prefix)
	end := strings.IndexAny(url[start:], "& \"'")
	if end == -1 {
		return url[start:]
	}
	return url[start : start+end]
}

// ExamScheduleType 考试安排类型
// 从 1 开始编码，避免零值为有效值
type ExamScheduleType int

const (
	CExamSchedule ExamScheduleType = iota + 1 // 1-正考安排
	DExamSchedule                             // 2-补考安排
)

// ParserJwxtGrades 解析成绩列表 HTML
func ParserJwxtGrades(htmlStr string) ([]types.JwxtGradeResponse, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlStr))
	if err != nil {
		return nil, err
	}

	var scoreList []types.JwxtGradeResponse
	doc.Find("#dataList tr:not(:first-child)").Each(func(i int, s *goquery.Selection) {
		td := s.Find("td")
		scoreTag := td.Eq(5).Find("a")
		score := types.JwxtGradeResponse{
			SerialNumber: getText(td.Eq(0)),
			Term:         getText(td.Eq(1)),
			CourseCode:   getText(td.Eq(2)),
			CourseName:   getText(td.Eq(3)),
			GroupName:    getText(td.Eq(4)),
			Score:        getText(scoreTag),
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
		// 从 <a> 链接的 href 中提取成绩明细参数
		if href, exists := scoreTag.Attr("href"); exists {
			score.Xs0101id = extractQueryParam(href, "xs0101id")
			score.Jx0404id = extractQueryParam(href, "jx0404id")
			score.Cj0708id = extractQueryParam(href, "cj0708id")
		}
		// zcj 与 score 一致
		score.Zcj = score.Score
		scoreList = append(scoreList, score)
	})

	return scoreList, nil
}

// ParserJwxtGradeDetail 解析成绩明细页 HTML（平时分/期末成绩明细）
func ParserJwxtGradeDetail(htmlStr string) (*types.JwxtGradeDetailResponse, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlStr))
	if err != nil {
		return nil, err
	}

	var detail types.JwxtGradeDetailResponse

	// #dataList 的第二行 tr 包含所有数据列
	// 列顺序：序号 | 期末成绩 | 期末成绩比例 | 实验成绩 | 实验成绩比例 | 平时成绩 | 平时成绩比例 | 总成绩
	tr := doc.Find("#dataList tr").Eq(1)
	if tr.Length() == 0 {
		return nil, fmt.Errorf("未找到成绩明细数据")
	}

	tds := tr.Find("td")
	// 注意：第一列是序号，从 td.Eq(1) 开始是期末成绩
	detail.FinalExamScore = getText(tds.Eq(1))
	detail.FinalExamRatio = getText(tds.Eq(2))
	detail.LabScore = getText(tds.Eq(3))
	detail.LabRatio = getText(tds.Eq(4))
	detail.RegularScore = getText(tds.Eq(5))
	detail.RegularRatio = getText(tds.Eq(6))
	detail.TotalScore = getText(tds.Eq(7))

	return &detail, nil
}

// ParseJwxtTextbooks 解析教材确认页 HTML
// 列顺序：课程编号 | 课程名称 | ISBN书号 | 教材名称 | 版次 | 出版社 | 备注 | 上课教师 | 上课院系 | 征订状态
func ParseJwxtTextbooks(htmlStr string) []types.JwxtTextbookItem {
	htmlStr = strings.TrimSpace(htmlStr)
	if htmlStr == "" {
		return nil
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlStr))
	if err != nil {
		return nil
	}

	var items []types.JwxtTextbookItem
	doc.Find("table.Nsb_table tr").Each(func(index int, tr *goquery.Selection) {
		if index == 0 {
			return // 跳过表头
		}
		tds := tr.Find("td")
		if tds.Length() < 11 {
			return
		}
		items = append(items, types.JwxtTextbookItem{
			CourseName:   getText(tds.Eq(1)),
			ISBN:         getText(tds.Eq(2)),
			TextbookName: getText(tds.Eq(3)),
			Edition:      getText(tds.Eq(4)),
			Publisher:    getText(tds.Eq(5)),
			Remark:       getText(tds.Eq(6)),
			Teacher:      getText(tds.Eq(7)),
			OrderStatus:  getText(tds.Eq(9)),
		})
	})

	return items
}

// ParseExamSchedule 解析考试安排 HTML
// examType 为 CExamSchedule（正考）或 DExamSchedule（补考）
func ParseExamSchedule(htmlStr string, examType ExamScheduleType) []types.JwxtExamScheduleResponse {
	htmlStr = strings.TrimSpace(htmlStr)
	if htmlStr == "" {
		return nil
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlStr))
	if err != nil {
		return nil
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
				CourseName: getText(tds.Eq(5)),
				Teacher:    getText(tds.Eq(6)),
				ExamTime:   getText(tds.Eq(7)),
				ExamRoom:   getText(tds.Eq(8)),
				SeatNum:    getText(tds.Eq(9)),
			}
		case DExamSchedule:
			item = types.JwxtExamScheduleResponse{
				CourseName: getText(tds.Eq(2)),
				Teacher:    getText(tds.Eq(6)),
				ExamTime:   getText(tds.Eq(8)),
				ExamRoom:   getText(tds.Eq(7)),
				SeatNum:    getText(tds.Eq(9)),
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
func parseCourseBlock(html, weekday, section string) types.JwxtClassScheduleResponse {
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

// ParserTrainingPlan 解析培养方案 HTML 表格，返回课程条目列表
// 注意：带 rowspan 的课程体系列在后续行中不存在，需根据 TD 数量判断偏移
func ParserTrainingPlan(htmlStr string) ([]types.JwxtTrainingPlanItem, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlStr))
	if err != nil {
		return nil, err
	}

	var items []types.JwxtTrainingPlanItem
	var currentSystem string

	// 查找主表格 #mxh 中的所有行
	doc.Find("#mxh tr").Each(func(index int, tr *goquery.Selection) {
		// 跳过前两行表头
		if index < 2 {
			return
		}

		tds := tr.Find("td")
		if tds.Length() < 10 {
			return
		}

		// 跳过小计行
		firstText := strings.TrimSpace(tds.First().Text())
		if firstText == "小计" {
			return
		}

		// 列偏移：课程体系列带 rowspan 时该列不存在，TD 数为 15（无课程体系列）
		// 完整行 16 个 TD（有课程体系列），偏移量 offset = 0
		// 后续行 15 个 TD（无课程体系列），偏移量 offset = -1
		offset := 0
		if tds.Length() == 15 {
			offset = -1
		}

		// 只有完整行（16TD）才包含课程体系列
		if offset == 0 {
			systemText := getText(tds.Eq(0))
			if systemText != "" {
				// 去除 (应修 X / 已修 Y) 后缀
				if idx := strings.Index(systemText, "(应修"); idx != -1 {
					systemText = strings.TrimSpace(systemText[:idx])
				} else if idx := strings.Index(systemText, "（应修"); idx != -1 {
					systemText = strings.TrimSpace(systemText[:idx])
				}
				currentSystem = systemText
			}
		}

		// 字段映射（偏移后）：
		// 16TD: 0=课程体系 1=选课组 2=课程编号 3=课程名称 4=完成情况 5=课程性质 6=课程属性 7=学分 ... 14=总学时 15=开设学期
		// 15TD: 0=选课组    1=课程编号 2=课程名称 3=完成情况 4=课程性质 5=课程属性 6=学分 ... 13=总学时 14=开设学期
		item := types.JwxtTrainingPlanItem{
			CourseSystem: currentSystem,
			CourseID:     getText(tds.Eq(2 + offset)),
			CourseName:   getText(tds.Eq(3 + offset)),
			Completion:   getText(tds.Eq(4 + offset)),
			CourseNature: getText(tds.Eq(5 + offset)),
			CourseAttr:   getText(tds.Eq(6 + offset)),
			Credit:       getText(tds.Eq(7 + offset)),
			TotalHours:   getText(tds.Eq(14 + offset)),
			Semester:     getText(tds.Eq(15 + offset)),
		}

		// 仅保留有课程名称的有效行
		if item.CourseName != "" {
			items = append(items, item)
		}
	})

	return items, nil
}
