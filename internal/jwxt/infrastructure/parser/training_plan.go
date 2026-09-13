package parser

import (
	"bytes"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/domye/campus/internal/jwxt/domain"
)

// resolveCourseSystem 解析本行所属的课程体系。
// 只有完整行（16 TD，offset==0）才带课程体系列；带 rowspan 的行沿用上一行的值。
func resolveCourseSystem(tds *goquery.Selection, offset int, currentSystem string) string {
	if offset != 0 {
		return currentSystem
	}
	systemText := getText(tds.Eq(0))
	if systemText == "" {
		return currentSystem
	}

	// 去除 (应修 X / 已修 Y) 后缀
	if before, _, ok := strings.Cut(systemText, "(应修"); ok {
		return strings.TrimSpace(before)
	}
	if before, _, ok := strings.Cut(systemText, "（应修"); ok {
		return strings.TrimSpace(before)
	}
	return systemText
}

// ParserTrainingPlanBytes 解析培养方案 HTML 表格 bytes，返回课程条目列表
// 注意：带 rowspan 的课程体系列在后续行中不存在，需根据 TD 数量判断偏移
func ParserTrainingPlanBytes(body []byte) ([]domain.JwxtTrainingPlanItem, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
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

		currentSystem = resolveCourseSystem(tds, offset, currentSystem)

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
