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

// ParseIdleClassrooms 解析教室课表 HTML，返回指定节次、星期和周次为空的教室名称。
// section 支持单个节次（如 "0102"）或范围（如 "01-11"、"0104"），
// 范围时教室在所有相关节次列都空闲才算空。
// currentWeek 为当前教学周（从开学日期算起），0 表示不检查周次。
func ParseIdleClassrooms(body []byte, weekday string, section string, currentWeek int) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	// 解析 section 为需要检查的列索引列表
	targetCols := resolveSectionCols(doc, section)
	if len(targetCols) == 0 {
		return nil, nil
	}

	// 找到 weekday 对应的列偏移（星期一=0 ... 星期日=6）
	weekdayOffset := -1
	for i, w := range weekdays {
		if w == weekday {
			weekdayOffset = i
			break
		}
	}
	if weekdayOffset < 0 {
		return nil, nil
	}

	// 计算所有目标单元格列
	var targetCellCols []int
	for _, col := range targetCols {
		targetCellCols = append(targetCellCols, col+weekdayOffset*6)
	}

	var idleRooms []string
	doc.Find("#kbtable tr").Each(func(rowIdx int, row *goquery.Selection) {
		if rowIdx < 2 {
			return
		}
		tds := row.Find("td")
		if tds.Length() == 0 {
			return
		}

		room := strings.TrimSpace(tds.Eq(0).Text())
		if room == "" {
			return
		}

		// 教室在所有目标列都空闲才算空
		isIdle := true
		for _, cellCol := range targetCellCols {
			if tds.Length() <= cellCol {
				isIdle = false
				break
			}
			cell := tds.Eq(cellCol)
			text := strings.TrimSpace(cell.Text())
			if text != "" && text != "\u00a0" {
				// 有课，检查周次
				if currentWeek > 0 {
					html, err := cell.Html()
					if err == nil && htmlWeekRangeContains(html, currentWeek) {
						isIdle = false
						break
					}
				} else {
					isIdle = false
					break
				}
			}
		}
		if isIdle {
			idleRooms = append(idleRooms, room)
		}
	})
	return idleRooms, nil
}

// resolveSectionCols 解析 section 参数，返回表头第2行中需要检查的列索引列表。
// 支持格式："0102"（单个）、"01-11"（范围）、"0104"（01到04的简写）。
func resolveSectionCols(doc *goquery.Document, section string) []int {
	// 收集表头第2行的列映射，但只取第一天的6列（colIdx 1-6）
	colMap := make(map[int]string)
	doc.Find("#kbtable tr").Each(func(rowIdx int, row *goquery.Selection) {
		if rowIdx != 1 {
			return
		}
		row.Find("td").Each(func(colIdx int, td *goquery.Selection) {
			if colIdx >= 1 && colIdx <= 6 {
				colMap[colIdx] = strings.TrimSpace(td.Text())
			}
		})
	})
	if len(colMap) == 0 {
		return nil
	}

	// 节次组 → 覆盖的节次范围
	sectionGroupRanges := []struct {
		tag  string
		from int
		to   int
	}{
		{"0102", 1, 2}, {"0304", 3, 4}, {"0506", 5, 6},
		{"0708", 7, 8}, {"091011", 9, 11}, {"12", 12, 12},
	}

	// 解析用户输入的节次范围
	from, to := parseSectionRange(section)
	if from <= 0 {
		return nil
	}

	// 找出与用户范围有交集的列
	var cols []int
	for _, g := range sectionGroupRanges {
		if g.to < from || g.from > to {
			continue
		}
		for colIdx, tag := range colMap {
			if tag == g.tag {
				cols = append(cols, colIdx)
			}
		}
	}
	return cols
}

// parseSectionRange 解析节次范围字符串。
// "0102" → (1,2)  "01-11" → (1,11)  "0104" → (1,4)  "12" → (12,12)  "091011" → (9,11)
func parseSectionRange(s string) (from, to int) {
	if i := strings.Index(s, "-"); i >= 0 {
		from = parseSectionNum(s[:i])
		to = parseSectionNum(s[i+1:])
		return
	}

	n := parseSectionNum(s)
	if n <= 0 {
		return 0, 0
	}

	switch len(s) {
	case 1, 2:
		return n, n
	case 4:
		from = n / 100
		to = n % 100
	case 6:
		from = parseSectionNum(s[:2])
		to = parseSectionNum(s[4:])
	default:
		return 0, 0
	}

	if from <= 0 || to <= 0 || from > to {
		return 0, 0
	}
	return
}

// parseSectionNum 从字符串中提取数字。
func parseSectionNum(s string) int {
	n := 0
	for _, r := range s {
		if r >= '0' && r <= '9' {
			n = n*10 + int(r-'0')
		}
	}
	return n
}

// htmlWeekRangeContains 检查单元格 HTML 中的周次范围是否包含指定周数。
// HTML 内容如 "课程A<br/>(1-8周)<br/>A班<br/>教室A"，按 <br> 分割后逐行判断。
func htmlWeekRangeContains(html string, week int) bool {
	// 统一 <br> / <br/> / <br /> 分隔
	html = strings.ReplaceAll(html, "<br/>", "<br>")
	html = strings.ReplaceAll(html, "<br />", "<br>")
	sections := strings.Split(html, "<br>")
	for _, section := range sections {
		// 每个 <br> 段内可能还有 \n 分隔的子行（如 "课程名\n(1-8周)"）
		for _, line := range strings.Split(section, "\n") {
			line = strings.TrimSpace(line)
			line = stripTags(line)
			if isWeekRangeLine(line) {
				return parseWeekRange(line, week)
			}
		}
	}
	return false
}

// stripTags 去掉 HTML 标签（粗略版，足以处理课程单元格）。
func stripTags(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

// parseWeekRange 解析周次范围字符串，判断是否包含指定周数。
// 支持格式：(1-16周)、(9周)、(1-9,11周[双周])、(1-9,11,13周[单周])
func parseWeekRange(s string, week int) bool {
	s = strings.Trim(s, "()")
	s = strings.TrimSuffix(s, "周")

	// 提取双周/单周标记
	isDouble, isSingle := false, false
	if strings.Contains(s, "[双周]") {
		isDouble = true
		s = strings.TrimSuffix(s, "[双周]")
	} else if strings.Contains(s, "[单周]") {
		isSingle = true
		s = strings.TrimSuffix(s, "[单周]")
	}

	// 解析逗号分隔的段：1-9,11,13
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if strings.Contains(part, "-") {
			bounds := strings.SplitN(part, "-", 2)
			from, to := parseWeekNum(bounds[0]), parseWeekNum(bounds[1])
			if week >= from && week <= to {
				return matchParity(week, isDouble, isSingle)
			}
		} else {
			if parseWeekNum(part) == week {
				return matchParity(week, isDouble, isSingle)
			}
		}
	}
	return false
}

// matchParity 单双周匹配。无标记时全部匹配。
func matchParity(week int, isDouble, isSingle bool) bool {
	if !isDouble && !isSingle {
		return true
	}
	if isDouble {
		return week%2 == 0
	}
	return week%2 == 1
}

// parseWeekNum 解析周次数字。
func parseWeekNum(s string) int {
	n := 0
	for _, r := range strings.TrimSpace(s) {
		if r >= '0' && r <= '9' {
			n = n*10 + int(r-'0')
		}
	}
	return n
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
