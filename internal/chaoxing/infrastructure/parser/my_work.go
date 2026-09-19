package parser

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/domye/campus/internal/chaoxing/domain"
)

var (
	// courseRe 从作业项文本中提取《课程名》，纯文本格式非 HTML 结构，保留正则。
	courseRe = regexp.MustCompile(`《([^》]+)》`)
)

// ParseAllWorks 从 my_work 页面 HTML 中提取全部作业信息。
func ParseAllWorks(html []byte) []domain.CourseWork {
	return parseWorks(html, false)
}

// ParseUnfinishedWorks 从 my_work 页面 HTML 中提取未提交且未截止的作业。
func ParseUnfinishedWorks(html []byte) []domain.CourseWork {
	return parseWorks(html, true)
}

// parseWorks 内部实现：unfinished=true 时仅保留未提交且未截止的作业。
func parseWorks(html []byte, unfinished bool) []domain.CourseWork {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(html))
	if err != nil {
		return nil
	}

	courseMap := make(map[string]*domain.CourseWork)
	doc.Find(`li[onclick]`).Each(func(_ int, sel *goquery.Selection) {
		if !isGoTaskItem(sel) {
			return
		}
		workName, workStatus, courseName, timeLeft := extractWorkFields(sel)
		if courseName == "" || workName == "" {
			return
		}

		if unfinished && !isUnfinishedWork(sel, workStatus) {
			return
		}

		if _, ok := courseMap[courseName]; !ok {
			courseMap[courseName] = &domain.CourseWork{Name: courseName}
		}
		courseMap[courseName].Works = append(courseMap[courseName].Works, domain.ChaoxingWork{
			WorkName: workName,
			TimeLeft: timeLeft,
		})
	})

	result := make([]domain.CourseWork, 0, len(courseMap))
	for _, cw := range courseMap {
		result = append(result, *cw)
	}
	return result
}

// isUnfinishedWork 判断作业是否未提交且未截止。
func isUnfinishedWork(sel *goquery.Selection, workStatus string) bool {
	if workStatus != "未提交" && workStatus != "未交" {
		return false
	}
	html, err := sel.Html()
	if err != nil {
		return false
	}
	return !strings.Contains(html, "task-work-gray")
}

// extractWorkFields 从单个作业条目提取字段：优先 aria-label，
// 任一字段缺失时回退到 HTML 结构（<p> / span[aria-hidden] / span.fr）。
func extractWorkFields(sel *goquery.Selection) (workName, workStatus, courseName, timeLeft string) {
	ariaLabel := sel.Find("[aria-label]").First().AttrOr("aria-label", "")
	workName, workStatus, courseName, timeLeft = parseAriaLabel(ariaLabel)

	if workName == "" {
		workName = strings.TrimSpace(sel.Find("p").First().Text())
	}
	if workStatus == "" {
		workStatus = strings.TrimSpace(sel.Find(`span[aria-hidden="true"]`).First().Text())
	}
	if courseName == "" {
		if cm := courseRe.FindStringSubmatch(sel.Text()); cm != nil {
			courseName = cm[1]
		}
	}
	// 从 <span class="fr"> 提取剩余时间（aria-label 无时间时的后备）
	if timeLeft == "" {
		timeLeft = strings.TrimSpace(sel.Find(`span.fr`).Text())
	}
	return workName, workStatus, courseName, timeLeft
}

// parseAriaLabel 从 aria-label 属性中解析作业信息。
// 格式: "作业名称{title}作业状态{status}所属课程{course}剩余时间{time}"（时间可选）
func parseAriaLabel(label string) (workName, workStatus, courseName, timeLeft string) {
	if label == "" {
		return "", "", "", ""
	}

	// 提取作业名称
	if _, after, ok := strings.Cut(label, "作业名称"); ok {
		if before, _, ok := strings.Cut(after, "作业状态"); ok {
			workName = before
		} else {
			workName = after
		}
	}

	// 提取作业状态
	if _, after, ok := strings.Cut(label, "作业状态"); ok {
		if before, _, ok := strings.Cut(after, "所属课程"); ok {
			workStatus = before
		} else {
			workStatus = after
		}
	}

	// 提取所属课程 + 剩余时间
	if _, after, ok := strings.Cut(label, "所属课程"); ok {
		if before, after2, ok := strings.Cut(after, "剩余时间"); ok {
			courseName = before
			timeLeft = after2
		} else {
			courseName = after
		}
	}

	return strings.TrimSpace(workName), strings.TrimSpace(workStatus), strings.TrimSpace(courseName), strings.TrimSpace(timeLeft)
}
