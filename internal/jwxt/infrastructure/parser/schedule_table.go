package parser

import (
	"bytes"
	"log"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/domye/campus/internal/jwxt/domain"
)

// ParseScheduleTable 解析班级/教师/教室/课程课表（kbcx/kbxx_*_ifr 响应）。
//
// 与个人课表（ParseClassSchedule）不同，此类课表是"实体 × 节次"网格：
//   - 表头第 1 行：&nbsp; + 星期一~星期日（各 colspan=6）
//   - 表头第 2 行：实体\节次 + 42 个节次组（0102/0304/0506/0708/091011/12 × 7 天）
//   - 数据行：行表头（实体名）+ 42 个单元格（.kbcontent1）
//
// 单元格为 <br> 分隔纯文本，行结构随课表类型而异：
//   - 班级/教师：课程名班级 / 教师 / (周次) / 教室
//   - 课程：课程名 / 班级名 / 教师 / (周次) / 教室
//   - 教室：课程名(教师) / (周次) / 班级列表 / 教室
func ParseScheduleTable(body []byte) ([]domain.JwxtScheduleTableItem, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	weekdays := []string{"星期一", "星期二", "星期三", "星期四", "星期五", "星期六", "星期日"}
	var items []domain.JwxtScheduleTableItem

	doc.Find("#kbtable tr").Each(func(rowIdx int, row *goquery.Selection) {
		// 前两行是表头：行1=星期，行2=节次组映射
		if rowIdx < 2 {
			return
		}

		entity := strings.TrimSpace(row.Find("td").First().Text())
		if entity == "" {
			return
		}

		row.Find("td").Each(func(colIdx int, td *goquery.Selection) {
			if colIdx == 0 { // 首列为行表头（实体名）
				return
			}
			text := strings.TrimSpace(td.Text())
			if text == "" || text == "\u00a0" {
				return
			}

			cell, ok := parseScheduleCell(td)
			if !ok {
				return
			}

			weekday := weekdays[(colIdx-1)/6]
			section := jieciGroup[(colIdx-1)%6]
			cell.EntityName = entity
			cell.Weekday = weekday
			cell.Section = section
			items = append(items, cell)
		})
	})

	return items, nil
}

// jieciGroup 表头第 2 行各列的节次组文本（按列序 0-5）。
var jieciGroup = []string{"第1,2节", "第3,4节", "第5,6节", "第7,8节", "第9,10,11节", "第12节"}

// parseScheduleCell 解析单个单元格（.kbcontent1），返回 (条目, 是否有效)。
func parseScheduleCell(td *goquery.Selection) (domain.JwxtScheduleTableItem, bool) {
	div := td.Find(".kbcontent1").First()
	if div.Length() == 0 {
		return domain.JwxtScheduleTableItem{}, false
	}

	html, err := div.Html()
	if err != nil {
		log.Printf("parseScheduleCell: Html() failed: %v", err)
		return domain.JwxtScheduleTableItem{}, false
	}

	plain := strings.ReplaceAll(html, "<br>", "\n")
	plain = strings.ReplaceAll(plain, "<br/>", "\n")

	var lines []string
	for _, l := range strings.Split(stripTagsAndEntities(plain), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			lines = append(lines, l)
		}
	}
	if len(lines) == 0 {
		return domain.JwxtScheduleTableItem{}, false
	}

	item := domain.JwxtScheduleTableItem{CourseName: lines[0]}
	weekIdx := findWeekRangeLine(lines)
	if weekIdx < 1 {
		return item, true
	}

	// 周次行之前的内容：
	//   weekIdx>=2：存在独立教师行（班级/教师/课程课表），lines[weekIdx-1] 为教师。
	//   weekIdx==1：无独立教师行（教室课表 4 行变体），课程名内嵌教师，需拆分。
	if weekIdx >= 2 {
		item.Teacher = lines[weekIdx-1]
	} else {
		// 教室课表 4 行变体：第一行为“课程名教师”，拆出课程名与教师。
		item.CourseName, item.Teacher = splitCourseTeacher(lines[0])
	}
	item.WeekRange = strings.Trim(lines[weekIdx], "()")

	// 周次行之后：教室课表为“班级列表 / 教室”，其余课表为“教室”。
	rest := lines[weekIdx+1:]
	switch len(rest) {
	case 1:
		item.ClassRoom = rest[0]
	case 2:
		item.ClassNames = rest[0]
		item.ClassRoom = rest[1]
	}

	return item, true
}

// findWeekRangeLine 返回形如 (7-11周) 的行下标；无则返回 -1。
func findWeekRangeLine(lines []string) int {
	for i, l := range lines {
		if isWeekRangeLine(l) {
			return i
		}
	}
	return -1
}

// splitCourseTeacher 从“课程名教师”拆出课程名与教师。
// 教室课表 4 行变体课程名内嵌教师（如“高等数学A1刘延年”），从尾部按 2-4 字中文姓名拆分。
func splitCourseTeacher(s string) (course, teacher string) {
	runes := []rune(s)
	for n := 4; n >= 2; n-- {
		if len(runes) <= n {
			continue
		}
		tail := string(runes[len(runes)-n:])
		if isChineseName(tail) {
			return string(runes[:len(runes)-n]), tail
		}
	}
	return s, ""
}

// isChineseName 粗略判断是否为中文姓名（全部为 CJK 字符）。
func isChineseName(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < 0x4e00 || r > 0x9fff {
			return false
		}
	}
	return true
}
