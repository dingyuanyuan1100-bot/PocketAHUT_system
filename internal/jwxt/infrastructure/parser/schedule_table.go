package parser

import (
	"bytes"
	"fmt"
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

	var items []domain.JwxtScheduleTableItem
	var parseErr error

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

			cell, ok, err := parseScheduleCell(td)
			if err != nil {
				parseErr = err
				return
			}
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
	if parseErr != nil {
		return nil, fmt.Errorf("解析课表单元格失败: %w", parseErr)
	}

	return items, nil
}

// jieciGroup 表头第 2 行各列的节次组文本（按列序 0-5）。
var jieciGroup = []string{"第1,2节", "第3,4节", "第5,6节", "第7,8节", "第9,10,11节", "第12节"}

// parseScheduleCell 解析单个单元格（.kbcontent1）。
// 返回 (条目, 是否有效, 错误)；Html() 序列化异常时返回 error 向上传播，不静默丢数据。
func parseScheduleCell(td *goquery.Selection) (domain.JwxtScheduleTableItem, bool, error) {
	div := td.Find(".kbcontent1").First()
	if div.Length() == 0 {
		return domain.JwxtScheduleTableItem{}, false, nil
	}

	html, err := div.Html()
	if err != nil {
		return domain.JwxtScheduleTableItem{}, false, err
	}

	lines := splitPlainLines(html)
	if len(lines) == 0 {
		return domain.JwxtScheduleTableItem{}, false, nil
	}

	item := domain.JwxtScheduleTableItem{CourseName: lines[0]}
	weekIdx := findWeekRangeLine(lines)
	if weekIdx < 1 {
		return item, true, nil
	}

	// 周次行之前的内容：
	//   weekIdx>=2：存在独立教师行（班级/教师/课程课表），lines[weekIdx-1] 为教师。
	//   weekIdx==1：无独立教师行（教室课表 4 行变体），课程名内嵌教师，需拆分。
	if weekIdx >= 2 {
		item.Teacher = lines[weekIdx-1]
	} else {
		// 教室课表 4 行变体：第一行为"课程名教师"，拆出课程名与教师。
		item.CourseName, item.Teacher = splitCourseTeacher(lines[0])
	}
	item.WeekRange = strings.Trim(lines[weekIdx], "()")

	// 周次行之后：教室课表为"班级列表 / 教室"，其余课表为"教室"。
	rest := lines[weekIdx+1:]
	switch len(rest) {
	case 1:
		item.ClassRoom = rest[0]
	case 2:
		item.ClassNames = rest[0]
		item.ClassRoom = rest[1]
	}

	return item, true, nil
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

// splitCourseTeacher 从"课程名教师"拆出课程名与教师。
// 教室课表 4 行变体课程名内嵌教师（如"高等数学A1刘延年"）。
// 教师姓名取尾部 2-4 字纯中文；课程名段可含字母/数字/括号等非中文，因此
// 以"尾部中文段之前存在非中文字符"为拆分前提，避免把纯中文课程名误拆。
func splitCourseTeacher(s string) (course, teacher string) {
	runes := []rune(s)
	// 从倒数第 4 位起尝试 2-4 字中文教师名
	for n := 4; n >= 2; n-- {
		if len(runes) <= n {
			continue
		}
		tail := string(runes[len(runes)-n:])
		if !isChineseName(tail) {
			continue
		}
		head := string(runes[:len(runes)-n])
		// 教师名之前须存在非中文（课程名常含级别字母/数字），否则视为纯中文课程名，不拆。
		if hasNonChinese(head) {
			return head, tail
		}
	}
	return s, ""
}

// hasNonChinese 判断字符串是否含非 CJK 字符。
func hasNonChinese(s string) bool {
	for _, r := range s {
		if r < 0x4e00 || r > 0x9fff {
			return true
		}
	}
	return false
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
