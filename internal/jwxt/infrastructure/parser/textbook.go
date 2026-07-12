package parser

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/domye/campus/internal/jwxt/domain"
)

// ParseJwxtTextbooks 解析教材确认页 HTML
// 列顺序：课程编号 | 课程名称 | ISBN书号 | 教材名称 | 版次 | 出版社 | 备注 | 上课教师 | 上课院系 | 征订状态
func ParseJwxtTextbooks(htmlStr string) []domain.JwxtTextbookItem {
	htmlStr = strings.TrimSpace(htmlStr)
	if htmlStr == "" {
		return nil
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlStr))
	if err != nil {
		return nil
	}

	var items []domain.JwxtTextbookItem
	doc.Find("table.Nsb_table tr").Each(func(index int, tr *goquery.Selection) {
		if index == 0 {
			return // 跳过表头
		}
		tds := tr.Find("td")
		if tds.Length() < 11 {
			return
		}
		items = append(items, domain.JwxtTextbookItem{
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

// ParseJwxtWeeklySchedule 解析按日期查询的周课表HTML
func ParseJwxtWeeklySchedule(htmlStr string) []domain.JwxtCourseItem {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlStr))
	if err != nil {
		return nil
	}

	var courses []domain.JwxtCourseItem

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
func parseWeeklyCourseTitle(title string, dayOfWeek int, section string) domain.JwxtCourseItem {
	item := domain.JwxtCourseItem{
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
func ParserTrainingPlan(htmlStr string) ([]domain.JwxtTrainingPlanItem, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlStr))
	if err != nil {
		return nil, err
	}

	var items []domain.JwxtTrainingPlanItem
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
		item := domain.JwxtTrainingPlanItem{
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
