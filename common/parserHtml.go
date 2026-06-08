package common

import (
	"log"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/domye/campus/types"
)

func ParserJwxtGrades(htmlStr string) []types.JwxtGradeResponse {

	// 加载 HTML
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlStr))
	if err != nil {
		log.Fatal(err)
	}

	var scoreList []types.JwxtGradeResponse

	// 解析表格 #dataList 下的每一行 tr（跳过表头 tr:first-child）
	doc.Find("#dataList tr:not(:first-child)").Each(func(i int, s *goquery.Selection) {
		td := s.Find("td") // 获取当前行所有 td

		score := types.JwxtGradeResponse{
			SerialNumber: getText(td.Eq(0)),           // 1.序号
			Term:         getText(td.Eq(1)),           // 2.开课学期
			CourseCode:   getText(td.Eq(2)),           // 3.课程编号
			CourseName:   getText(td.Eq(3)),           // 4.课程名称
			GroupName:    getText(td.Eq(4)),           // 5.分组名
			Score:        getText(td.Eq(5).Find("a")), // 6.成绩（取a标签）
			ScoreTag:     getText(td.Eq(6)),           // 7.成绩标识
			Credit:       getText(td.Eq(7)),           // 8.学分
			TotalHours:   getText(td.Eq(8)),           // 9.总学时
			GPA:          getText(td.Eq(9)),           // 10.绩点
			RetakeTerm:   getText(td.Eq(10)),          // 11.补重学期
			ExamMethod:   getText(td.Eq(11)),          // 12.考核方式
			ExamType:     getText(td.Eq(12)),          // 13.考试性质
			CourseAttr:   getText(td.Eq(13)),          // 14.课程属性
			CourseNature: getText(td.Eq(14)),          // 15.课程性质
			ElectiveType: getText(td.Eq(15)),          // 16.通选课类别
		}

		scoreList = append(scoreList, score)
	})

	return scoreList
}

// 封装：获取元素文本（自动去空格）
func getText(s *goquery.Selection) string {
	return strings.TrimSpace(s.Text())
}

// ExamScheduleType 考试安排类型
type ExamScheduleType int

const (
	CExamSchedule ExamScheduleType = iota // 集中考试（教务考试安排）
	DExamSchedule                         // 分散考试（考务安排）
)

// ParseExamSchedule 解析考试安排 HTML，根据 examType 选择不同的列映射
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
				SerialNum:   "",
				Campus:      "",
				ExamCampus:  "",
				ExamSession: tds.Eq(3).Text() + "周 周" + tds.Eq(4).Text(), // 考试场次（周次+星期+节次）
				CourseCode:  getText(tds.Eq(1)),                          // 课程编号
				CourseName:  getText(tds.Eq(2)),                          // 课程名称
				Teacher:     getText(tds.Eq(6)),                          // 监考老师
				ExamTime:    getText(tds.Eq(8)),                          // 考试时间
				ExamRoom:    getText(tds.Eq(7)),                          // 考试教室
				SeatNum:     getText(tds.Eq(9)),                          // 座位号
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

	// 获取学期
	semester := strings.TrimSpace(doc.Find("#xnxq01id option[selected]").Text())

	// 遍历课程表行
	doc.Find("#kbtable tr").Each(func(rowIdx int, row *goquery.Selection) {
		// 第一行是表头，跳过
		if rowIdx == 0 {
			return
		}

		// 获取节次信息
		sectionText := strings.TrimSpace(row.Find("th").First().Text())
		if !strings.Contains(sectionText, "第") || strings.Contains(sectionText, "备注") {
			return
		}

		// 遍历 td：周一 ~ 周日
		row.Find("td").Each(func(colIdx int, td *goquery.Selection) {
			if colIdx >= len(weekdays) {
				return
			}

			// 取详细信息（带老师的隐藏div），选择非sykb类的kbcontent
			detailDivs := td.Find(".kbcontent")
			if detailDivs.Length() == 0 {
				return
			}

			// 获取第一个kbcontent的HTML（非sykb类的）
			var detailHtml string
			detailDivs.Each(func(i int, s *goquery.Selection) {
				if detailHtml != "" {
					return
				}
				// 跳过sykb类的div
				if s.HasClass("sykb1") || s.HasClass("sykb2") {
					return
				}
				// 跳过空的div
				text := strings.TrimSpace(s.Text())
				if text == "" || text == "\u00a0" {
					return
				}
				h, _ := s.Html()
				detailHtml = h
			})

			if detailHtml == "" {
				return
			}

			// 按 ---- 分隔多门课程（支持不同长度的分隔符）
			var courseBlocks []string
			if strings.Contains(detailHtml, "----------------------") {
				// 22个-
				courseBlocks = strings.Split(detailHtml, "----------------------")
			} else if strings.Contains(detailHtml, "---------------------") {
				// 21个-，后面可能跟<br>或<br/>
				blocks := strings.Split(detailHtml, "---------------------")
				for i, block := range blocks {
					if i < len(blocks)-1 {
						// 移除末尾的<br>或<br/>
						block = strings.TrimSuffix(block, "<br>")
						block = strings.TrimSuffix(block, "<br/>")
					}
					courseBlocks = append(courseBlocks, block)
				}
			} else {
				courseBlocks = []string{detailHtml}
			}

			for _, block := range courseBlocks {
				block = strings.TrimSpace(block)
				if block == "" {
					continue
				}

				course := parseCourseBlock(block, weekdays[colIdx], sectionText, semester)
				if course.CourseName != "" {
					list = append(list, course)
				}
			}
		})
	})

	return list, nil
}

// parseCourseBlock 解析单个课程块
func parseCourseBlock(html, weekday, section, semester string) types.JwxtClassScheduleResponse {
	// 统一处理 <br> 和 <br/>
	html = strings.ReplaceAll(html, "<br>", "<br/>")

	lines := strings.Split(html, "<br/>")
	if len(lines) < 2 {
		return types.JwxtClassScheduleResponse{}
	}

	var courseName, teacher, weekRange, classroom string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		line = strings.ReplaceAll(line, "&nbsp;", " ")
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		// 处理 <font title='xxx'> 标签（只有带title属性的才是信息标签）
		if strings.Contains(line, "<font title=") {
			// 提取title属性值和文本内容
			titleMatch := extractFontInfo(line)
			if titleMatch.title == "老师" {
				teacher = titleMatch.text
			} else if titleMatch.title == "周次(节次)" {
				weekRange = titleMatch.text
			} else if titleMatch.title == "教室" {
				classroom = titleMatch.text
			}
		} else if courseName == "" {
			// 普通文本或包含其他标签（如<font color=），作为课程名称
			cleanText := stripTags(line)
			// 处理HTML实体：&nbsp; 和 &nbsp（无分号的情况）
			cleanText = strings.ReplaceAll(cleanText, "&nbsp;", " ")
			cleanText = strings.ReplaceAll(cleanText, "&nbsp", " ")
			cleanText = strings.TrimSpace(cleanText)
			if cleanText != "" {
				courseName = cleanText
			}
		}
	}

	return types.JwxtClassScheduleResponse{
		CourseName: courseName,
		Teacher:    teacher,
		Weekday:    weekday,
		Section:    section,
		WeekRange:  weekRange,
		ClassRoom:  classroom,
		Semester:   semester,
	}
}

// fontInfo font标签信息
type fontInfo struct {
	title string
	text  string
}

// extractFontInfo 提取font标签的title和文本内容
func extractFontInfo(html string) fontInfo {
	result := fontInfo{}

	// 提取title属性值: title='xxx' 或 title="xxx"
	titleIdx := strings.Index(html, "title=")
	if titleIdx == -1 {
		return result
	}

	rest := html[titleIdx+6:]
	var quote string
	if strings.HasPrefix(rest, "'") {
		quote = "'"
	} else if strings.HasPrefix(rest, "\"") {
		quote = "\""
	} else {
		return result
	}

	rest = rest[1:]
	endIdx := strings.Index(rest, quote)
	if endIdx == -1 {
		return result
	}
	result.title = rest[:endIdx]

	// 提取文本内容：>xxx<
	gtIdx := strings.Index(rest, ">")
	if gtIdx != -1 {
		textRest := rest[gtIdx+1:]
		ltIdx := strings.Index(textRest, "<")
		if ltIdx != -1 {
			result.text = strings.TrimSpace(textRest[:ltIdx])
		}
	}

	return result
}

// stripTags 简单去除 HTML 标签
func stripTags(s string) string {
	// 简单的正则替换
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
	return strings.TrimSpace(result.String())
}
